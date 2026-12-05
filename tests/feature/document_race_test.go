package feature_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// The framework's test copies are named <database>_test_<n>; match the database name, not the whole URL.
var testDatabaseURL = regexp.MustCompile(`/[^/?@]+_test_\d+(\?.*)?$`)

// raceEmailDomain marks the users that the race tests commit, so a later run can find and delete leftovers.
const raceEmailDomain = "@race.test.invalid"

// committed opens a pool of its own on the test database copy and commits a user with a business and a customer
// through it, so goroutines get real transactions on separate connections, which the per-test transaction cannot
// give. The rows are removed again when the test ends.
func committed(t *testing.T) (ctx context.Context, user models.User, customer models.Customer) {
	t.Helper()

	client := tests.New(t)
	url := config.From(client.Context()).Database.URL
	if !testDatabaseURL.MatchString(url) {
		t.Fatal("refusing to commit rows: the configured database is not a numbered test copy")
	}
	pool, err := db.Open(db.Config{URL: url, MaxConnections: 25}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	ctx = pool.Context(client.Context())

	// A killed run skips t.Cleanup and leaves committed rows behind, which redden other tests; clear them first.
	if _, err := model.Query[models.User]().WhereLike("email", "%"+raceEmailDomain, false).Delete(ctx); err != nil {
		t.Fatalf("removing the users that earlier race runs left behind: %v", err)
	}

	user, err = factories.User.Create(ctx, func(u *models.User) {
		u.Email = strings.Replace(u.Email, "@", ".", 1) + raceEmailDomain
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup := pool.Context(context.WithoutCancel(client.Context()))
		if _, err := model.Query[models.User]().WhereEq("id", user.ID).Delete(cleanup); err != nil {
			t.Errorf("removing the committed test user: %v", err)
		}
		pool.Pool().Close()
	})
	if _, err := factories.Business.For("user", user).Create(ctx); err != nil {
		t.Fatal(err)
	}
	customer, err = factories.Customer.For("user", user).Create(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return ctx, user, customer
}

func raceInput(ctx context.Context, customer models.Customer, typ models.DocumentType) actions.DocumentInput {
	return actions.DocumentInput{
		Type:       typ,
		CustomerID: customer.ID,
		IssueDate:  actions.Today(ctx),
		Language:   "th",
		Items:      []actions.ItemInput{{Description: "Race", Quantity: numeric.FromInt(1), UnitPrice: numeric.MustParse("10.00")}},
	}
}

// race runs every function at once and returns what each returned.
func race(fns ...func() error) []error {
	var (
		wg      sync.WaitGroup
		start   = make(chan struct{})
		results = make([]error, len(fns))
	)
	for i, fn := range fns {
		wg.Go(func() {
			<-start
			results[i] = fn()
		})
	}
	close(start)
	wg.Wait()

	return results
}

func TestTwentyConcurrentInvoicesGetTwentyDistinctNumbers(t *testing.T) {
	ctx, user, customer := committed(t)

	const workers = 20
	input := raceInput(ctx, customer, models.Invoice)

	numbers := make([]string, workers)
	fns := make([]func() error, workers)
	for i := range workers {
		fns[i] = func() error {
			doc, err := actions.CreateDocument(ctx, &user, input)
			if err == nil {
				numbers[i] = doc.Number
			}

			return err
		}
	}
	for _, err := range race(fns...) {
		if err != nil {
			t.Errorf("a concurrent create failed: %v", err)
		}
	}

	period := actions.Today(ctx).Format("200601")
	want := make([]string, workers)
	for i := range workers {
		want[i] = fmt.Sprintf("INV-%s-%04d", period, i+1)
	}
	slices.Sort(numbers)
	if !slices.Equal(numbers, want) {
		t.Errorf("numbers are\n%v\nwant\n%v", numbers, want)
	}

	stored, err := model.Query[models.Document]().WhereEq("user_id", user.ID).Count(ctx)
	if err != nil || stored != workers {
		t.Errorf("stored %d documents (err %v), want %d", stored, err, workers)
	}
}

func TestConvertingOneInvoiceConcurrentlyIssuesExactlyOneReceipt(t *testing.T) {
	ctx, user, customer := committed(t)
	invoice, err := actions.CreateDocument(ctx, &user, raceInput(ctx, customer, models.Invoice))
	if err != nil {
		t.Fatal(err)
	}

	fns := make([]func() error, 10)
	for i := range fns {
		fns[i] = func() error {
			_, err := actions.ConvertDocument(ctx, &user, invoice.ID)

			return err
		}
	}
	converted := 0
	for _, err := range race(fns...) {
		switch {
		case err == nil:
			converted++
		case !errors.Is(err, actions.ErrNotConvertible):
			t.Errorf("unexpected error: %v", err)
		}
	}

	receipts, err := model.Query[models.Document]().WhereEq("source_document_id", invoice.ID).Count(ctx)
	if converted != 1 || err != nil || receipts != 1 {
		t.Errorf("%d conversions succeeded and %d receipts exist (err %v), want 1 and 1", converted, receipts, err)
	}
}

func TestVoidingAndConvertingTheSameInvoiceAtOnceHasOneWinner(t *testing.T) {
	ctx, user, customer := committed(t)

	for range 10 {
		invoice, err := actions.CreateDocument(ctx, &user, raceInput(ctx, customer, models.Invoice))
		if err != nil {
			t.Fatal(err)
		}

		results := race(
			func() error { return actions.VoidDocument(ctx, &user, invoice.ID) },
			func() error { _, err := actions.ConvertDocument(ctx, &user, invoice.ID); return err },
		)

		receipts, err := model.Query[models.Document]().WhereEq("source_document_id", invoice.ID).Count(ctx)
		if err != nil {
			t.Fatal(err)
		}
		fresh, err := model.Find[models.Document](ctx, invoice.ID)
		if err != nil {
			t.Fatal(err)
		}

		switch {
		case results[0] == nil && errors.Is(results[1], actions.ErrNotConvertible):
			if fresh.Status != models.StatusVoid || receipts != 0 {
				t.Fatalf("void won, but the invoice is %s with %d receipts", fresh.Status, receipts)
			}
		case results[1] == nil && errors.Is(results[0], actions.ErrNotVoidable):
			if fresh.Status != models.StatusClosed || receipts != 1 {
				t.Fatalf("convert won, but the invoice is %s with %d receipts", fresh.Status, receipts)
			}
		default:
			t.Fatalf("void returned %v, convert returned %v; want exactly one to win", results[0], results[1])
		}
	}
}
