package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func receiptOn(day, subtotal string, typ models.DocumentType, status models.DocumentStatus) func(*models.Document) {
	return func(d *models.Document) {
		d.Type, d.Status, d.IssueDate = typ, status, mustDate(day)
		d.Subtotal = numeric.MustParse(subtotal)
		d.VATAmount = numeric.MustParse("70.00")
		d.Total = numeric.MustParse("1070.00")
	}
}

func entryOf(day, amount string, kind models.EntryKind) func(*models.LedgerEntry) {
	return func(e *models.LedgerEntry) {
		e.EntryDate, e.Kind = mustDate(day), kind
		e.Amount = numeric.MustParse(amount)
		e.VATAmount = numeric.MustParse("35.00")
		e.Total = numeric.MustParse("535.00")
	}
}

func TestGuestsCannotReachTheSummary(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/summary").AssertRedirect("/login")
}

func TestTheSummaryCountsLiveReceiptsAndEntriesBeforeVAT(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))
	document := func(day, subtotal string, typ models.DocumentType, status models.DocumentStatus) {
		client.Create(factories.Document.For("user", user).For("customer", customer), receiptOn(day, subtotal, typ, status))
	}
	document("2025-03-10", "1000.00", models.Receipt, models.StatusClosed)
	document("2025-03-11", "999.00", models.Receipt, models.StatusVoid)
	document("2025-03-12", "888.00", models.Quotation, models.StatusOpen)
	document("2025-03-13", "777.00", models.Invoice, models.StatusOpen)

	expenseCategory := client.Create(factories.Category.For("user", user))
	incomeCategory := client.Create(factories.Category.For("user", user), kindOf(models.KindIncome))
	entry := func(category models.Category, day, amount string, kind models.EntryKind) {
		client.Create(factories.LedgerEntry.For("user", user).For("category", category), entryOf(day, amount, kind))
	}
	entry(incomeCategory, "2025-03-20", "200.00", models.KindIncome)
	entry(expenseCategory, "2025-03-21", "500.00", models.KindExpense)
	entry(expenseCategory, "2025-03-22", "100.00", models.KindExpense)
	entry(expenseCategory, "2025-12-31", "40.00", models.KindExpense)
	entry(expenseCategory, "2026-01-01", "7.00", models.KindExpense)
	entry(expenseCategory, "2024-12-31", "5.00", models.KindExpense)

	acting := client.ActingAs(&user)
	acting.Get("/summary?year=2025").
		AssertOK().
		AssertInertia("Summary").
		AssertProp("year", 2025).
		AssertProp("months.2.month", "2025-03-01").
		AssertProp("months.2.receipts", "1000.00").
		AssertProp("months.2.other_income", "200.00").
		AssertProp("months.2.expenses", "600.00").
		AssertProp("months.2.net", "600.00").
		AssertProp("months.11.expenses", "40.00").
		AssertProp("months.11.net", "-40.00").
		AssertProp("months.0.expenses", "0.00").
		AssertProp("totals.receipts", "1000.00").
		AssertProp("totals.other_income", "200.00").
		AssertProp("totals.expenses", "640.00").
		AssertProp("totals.net", "560.00")

	acting.Get("/summary?year=2026").
		AssertProp("months.0.expenses", "7.00").
		AssertProp("totals.expenses", "7.00").
		AssertProp("totals.receipts", "0.00")
}

func TestReceiptsOnTheYearBoundaryBelongToTheirOwnYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))
	for day, subtotal := range map[string]string{"2024-12-31": "5.00", "2025-12-31": "300.00", "2026-01-01": "50.00"} {
		client.Create(factories.Document.For("user", user).For("customer", customer), receiptOn(day, subtotal, models.Receipt, models.StatusClosed))
	}

	acting := client.ActingAs(&user)
	acting.Get("/summary?year=2025").
		AssertProp("months.11.receipts", "300.00").
		AssertProp("months.0.receipts", "0.00").
		AssertProp("totals.receipts", "300.00")
	acting.Get("/summary?year=2026").
		AssertProp("months.0.receipts", "50.00").
		AssertProp("totals.receipts", "50.00")
}

func TestTheSummaryAlwaysHasTwelveMonthsAndExcludesOtherUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", other))
	category := client.Create(factories.Category.For("user", other))
	client.Create(factories.Document.For("user", other).For("customer", customer), receiptOn("2025-03-10", "1000.00", models.Receipt, models.StatusClosed))
	client.Create(factories.LedgerEntry.For("user", other).For("category", category), entryOf("2025-03-10", "500.00", models.KindExpense))

	client.ActingAs(&user).Get("/summary?year=2025").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("months", 12)
		}).
		AssertProp("months.2.receipts", "0.00").
		AssertProp("months.2.expenses", "0.00").
		AssertProp("totals.net", "0.00")
}

func TestAYearOutsideTheRangeFallsBackToThisYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	current := actions.Today(client.Context()).Year

	acting := client.ActingAs(&user)
	acting.Get("/summary").AssertProp("year", current).AssertProp("years.0", current).AssertProp("years.2", current-2)
	acting.Get("/summary?year=1999").AssertProp("year", current)
	acting.Get("/summary?year=9999").AssertProp("year", current)
	acting.Get("/summary?year=abc").AssertProp("year", current)
	acting.Get("/summary?year=2000").AssertProp("year", 2000)
}

func TestTheDashboardCarriesThisMonthsFigures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))
	expenseCategory := client.Create(factories.Category.For("user", user))
	incomeCategory := client.Create(factories.Category.For("user", user), kindOf(models.KindIncome))
	today := actions.Today(client.Context()).String()
	lastYear := actions.Today(client.Context()).AddYears(-1).String()

	client.Create(factories.Document.For("user", user).For("customer", customer), receiptOn(today, "1000.00", models.Receipt, models.StatusClosed))
	client.Create(factories.LedgerEntry.For("user", user).For("category", incomeCategory), entryOf(today, "200.00", models.KindIncome))
	client.Create(factories.LedgerEntry.For("user", user).For("category", expenseCategory), entryOf(today, "500.00", models.KindExpense))
	client.Create(factories.LedgerEntry.For("user", user).For("category", expenseCategory), entryOf(lastYear, "9000.00", models.KindExpense))

	client.ActingAs(&user).Get("/dashboard").
		AssertInertia("Dashboard").
		AssertProp("month_income", "1200.00").
		AssertProp("month_expenses", "500.00").
		AssertProp("month_net", "700.00")
}

func TestTheDashboardIgnoresOtherMonthsOfTheYear(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))
	category := client.Create(factories.Category.For("user", user))
	today := actions.Today(client.Context())
	// Another month of the same year; the factory may date it after today.
	other := time.January
	if today.Month == time.January {
		other = time.February
	}
	otherDay := date.Date{Year: today.Year, Month: other, Day: 10}.String()

	client.Create(factories.LedgerEntry.For("user", user).For("category", category), entryOf(today.String(), "500.00", models.KindExpense))
	client.Create(factories.LedgerEntry.For("user", user).For("category", category), entryOf(otherDay, "9000.00", models.KindExpense))
	client.Create(factories.Document.For("user", user).For("customer", customer), receiptOn(otherDay, "7000.00", models.Receipt, models.StatusClosed))

	client.ActingAs(&user).Get("/dashboard").
		AssertProp("month_income", "0.00").
		AssertProp("month_expenses", "500.00").
		AssertProp("month_net", "-500.00")
}
