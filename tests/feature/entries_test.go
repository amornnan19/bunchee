package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func kindOf(kind models.EntryKind) func(*models.Category) {
	return func(c *models.Category) { c.Kind = kind }
}

func mustDate(day string) date.Date {
	parsed, err := date.Parse(day)
	if err != nil {
		panic(err)
	}

	return parsed
}

func entryOn(day string, kind models.EntryKind) func(*models.LedgerEntry) {
	return func(e *models.LedgerEntry) {
		e.EntryDate = mustDate(day)
		e.Kind = kind
	}
}

func entryForm(category models.Category, overrides map[string]string) url.Values {
	form := url.Values{
		"kind":        {string(category.Kind)},
		"category_id": {fmt.Sprint(category.ID)},
		"entry_date":  {"2026-01-15"},
		"description": {"Printer paper"},
		"amount":      {"1000.00"},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}

	return form
}

func TestGuestsCannotReachEntries(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/entries").AssertRedirect("/login")
	client.WithoutRedirects().Get("/entries/create").AssertRedirect("/login")
	client.WithoutRedirects().Post("/entries", url.Values{}).AssertRedirect("/login")
	client.AssertDatabaseEmpty("ledger_entries")
}

func TestStoringAnExpenseWithVATAndWithholdingStoresTheTotal(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))

	client.ActingAs(&user).From("/entries/create").Post("/entries", entryForm(category, map[string]string{
		"counterparty":        "Paper Co.",
		"counterparty_tax_id": "0105500000001",
		"vat_amount":          "70.00",
		"withholding_amount":  "30.00",
		"total":               "1.00",
	})).
		AssertRedirect("/entries").
		AssertSessionHas("status", "บันทึกรายการแล้ว")

	client.AssertDatabaseCount("ledger_entries", 1)
	client.AssertDatabaseHas("ledger_entries", db.Values{
		"user_id":             user.ID,
		"category_id":         category.ID,
		"kind":                "expense",
		"entry_date":          "2026-01-15",
		"description":         "Printer paper",
		"counterparty":        "Paper Co.",
		"counterparty_tax_id": "0105500000001",
		"amount":              "1000.00",
		"vat_amount":          "70.00",
		"withholding_amount":  "30.00",
		"total":               "1070.00",
		"attachment_path":     nil,
	})
}

func TestStoringIncomeWithBlankVATAndWithholdingDefaultsThemToZero(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user), kindOf(models.KindIncome))

	client.ActingAs(&user).From("/entries/create").
		Post("/entries", entryForm(category, map[string]string{"vat_amount": "", "withholding_amount": ""})).
		AssertRedirect("/entries")

	client.AssertDatabaseHas("ledger_entries", db.Values{
		"kind": "income", "amount": "1000.00", "vat_amount": "0.00", "withholding_amount": "0.00", "total": "1000.00",
	})
}

func TestTheIndexListsOnlyOwnEntriesAndHonoursTheFilters(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	expenseCategory := client.Create(factories.Category.For("user", user))
	otherExpenseCategory := client.Create(factories.Category.For("user", user))
	incomeCategory := client.Create(factories.Category.For("user", user), kindOf(models.KindIncome))
	rivalCategory := client.Create(factories.Category.For("user", other))

	entry := func(category models.Category, owner models.User, day string, kind models.EntryKind) models.LedgerEntry {
		return client.Create(factories.LedgerEntry.For("user", owner).For("category", category), entryOn(day, kind))
	}
	january := entry(expenseCategory, user, "2026-01-31", models.KindExpense)
	february := entry(otherExpenseCategory, user, "2026-02-01", models.KindExpense)
	income := entry(incomeCategory, user, "2026-01-01", models.KindIncome)
	entry(rivalCategory, other, "2026-01-10", models.KindExpense)

	acting := client.ActingAs(&user)
	acting.Get("/entries").
		AssertOK().
		AssertInertia("Entries/Index").
		AssertProp("entries.total", 3).
		AssertProp("entries.data.0.id", february.ID).
		AssertProp("entries.data.0.category.id", otherExpenseCategory.ID).
		AssertProp("entries.data.0.has_attachment", false)

	acting.Get("/entries?kind=income").
		AssertInertia("Entries/Index").
		AssertProp("entries.total", 1).
		AssertProp("entries.data.0.id", income.ID).
		AssertProp("filters.kind", "income")
	acting.Get("/entries?kind=bogus").AssertInertia("Entries/Index").AssertProp("entries.total", 3).AssertProp("filters.kind", "")

	acting.Get("/entries?month=2026-01").
		AssertInertia("Entries/Index").
		AssertProp("entries.total", 2).
		AssertProp("entries.data.0.id", january.ID).
		AssertProp("filters.month", "2026-01")
	acting.Get("/entries?month=2026-13").AssertInertia("Entries/Index").AssertProp("entries.total", 3).AssertProp("filters.month", "")

	acting.Get(fmt.Sprintf("/entries?category_id=%d", expenseCategory.ID)).
		AssertInertia("Entries/Index").
		AssertProp("entries.total", 1).
		AssertProp("entries.data.0.id", january.ID)
	acting.Get(fmt.Sprintf("/entries?category_id=%d", rivalCategory.ID)).AssertInertia("Entries/Index").AssertProp("entries.total", 0)
}

func TestTheCreatePageOffersTheCategoriesOfTheKindAndToday(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Category.For("user", user), categoryNamed(models.KindExpense, "Rent"))
	client.Create(factories.Category.For("user", user), categoryNamed(models.KindExpense, "Aaa"))
	client.Create(factories.Category.For("user", user), categoryNamed(models.KindIncome, "Interest"))

	acting := client.ActingAs(&user)
	acting.Get("/entries/create").
		AssertOK().
		AssertInertia("Entries/Create").
		AssertProp("kind", "expense").
		AssertProp("categories.0.name", "Aaa").
		AssertProp("categories.1.name", "Rent").
		AssertProp("today", actions.Today(client.Context()).String())
	acting.Get("/entries/create?kind=income").
		AssertProp("kind", "income").
		AssertProp("categories.0.name", "Interest")
	acting.Get("/entries/create?kind=bogus").AssertProp("kind", "expense")
}

func TestUpdatingAnEntryChangesTheFieldsButNeverTheKind(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	incomeCategory := client.Create(factories.Category.For("user", user), kindOf(models.KindIncome))
	entry := client.Create(factories.LedgerEntry.For("user", user).For("category", category))
	acting := client.ActingAs(&user)

	acting.Get(fmt.Sprintf("/entries/%d/edit", entry.ID)).
		AssertOK().
		AssertInertia("Entries/Edit").
		AssertProp("entry.id", entry.ID).
		AssertProp("categories.0.id", category.ID)

	form := entryForm(incomeCategory, map[string]string{"description": "Changed", "amount": "200", "vat_amount": "14"})
	acting.From("/entries").Put(fmt.Sprintf("/entries/%d", entry.ID), form).AssertRedirectBackWithErrors("category_id")
	client.AssertDatabaseHas("ledger_entries", db.Values{"id": entry.ID, "category_id": category.ID, "kind": "expense"})
	client.AssertDatabaseMissing("ledger_entries", db.Values{"description": "Changed"})

	form = entryForm(category, map[string]string{"kind": "income", "description": "Changed", "amount": "200", "vat_amount": "14"})
	acting.From("/entries").Put(fmt.Sprintf("/entries/%d", entry.ID), form).
		AssertRedirect("/entries").
		AssertSessionHas("status", "บันทึกรายการแล้ว")
	client.AssertDatabaseHas("ledger_entries", db.Values{
		"id": entry.ID, "kind": "expense", "description": "Changed", "amount": "200.00", "vat_amount": "14.00", "total": "214.00",
	})
}

func TestDeletingAnEntryRemovesIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	entry := client.Create(factories.LedgerEntry.For("user", user).For("category", category))

	client.ActingAs(&user).Delete(fmt.Sprintf("/entries/%d", entry.ID)).
		AssertRedirect("/entries").
		AssertSessionHas("status", "ลบรายการแล้ว")

	client.AssertModelMissing(&entry)
}

func TestAFutureDateIsInvalidButTodayPasses(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	today := actions.Today(client.Context())
	acting := client.ActingAs(&user).From("/entries/create")

	acting.Post("/entries", entryForm(category, map[string]string{"entry_date": today.AddDays(1).String()})).
		AssertRedirectBackWithErrors("entry_date")
	client.AssertDatabaseEmpty("ledger_entries")

	acting.Post("/entries", entryForm(category, map[string]string{"entry_date": today.String()})).AssertRedirect("/entries")
	client.AssertDatabaseCount("ledger_entries", 1)
}

func TestVATOrWithholdingAboveTheAmountIsInvalid(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	acting := client.ActingAs(&user).From("/entries/create")

	acting.Post("/entries", entryForm(category, map[string]string{"vat_amount": "1000.01"})).AssertRedirectBackWithErrors("vat_amount")
	acting.Post("/entries", entryForm(category, map[string]string{"withholding_amount": "1000.01"})).
		AssertRedirectBackWithErrors("withholding_amount")
	client.AssertDatabaseEmpty("ledger_entries")

	acting.Post("/entries", entryForm(category, map[string]string{"vat_amount": "1000.00", "withholding_amount": "1000.00"})).
		AssertRedirect("/entries")
}

func TestAnInvalidAmountIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	acting := client.ActingAs(&user).From("/entries/create")

	for _, amount := range []string{"0", "-5", "10.001", "", "1000000000"} {
		acting.Post("/entries", entryForm(category, map[string]string{"amount": amount})).
			AssertRedirectBackWithErrors("amount")
	}

	client.AssertDatabaseEmpty("ledger_entries")
}

func TestAnInvalidTaxIDOrMissingDescriptionIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	acting := client.ActingAs(&user).From("/entries/create")

	acting.Post("/entries", entryForm(category, map[string]string{"counterparty_tax_id": "123456789012"})).
		AssertRedirectBackWithErrors("counterparty_tax_id")
	acting.Post("/entries", entryForm(category, map[string]string{"description": ""})).AssertRedirectBackWithErrors("description")

	client.AssertDatabaseEmpty("ledger_entries")
}

func TestTheCategoryMustBeOwnAndOfTheEntrysKind(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	expenseCategory := client.Create(factories.Category.For("user", user))
	incomeCategory := client.Create(factories.Category.For("user", user), kindOf(models.KindIncome))
	rivalCategory := client.Create(factories.Category.For("user", other))
	entry := client.Create(factories.LedgerEntry.For("user", user).For("category", expenseCategory))
	acting := client.ActingAs(&user).From("/entries/create")

	acting.Post("/entries", entryForm(rivalCategory, nil)).AssertRedirectBackWithErrors("category_id")
	acting.Post("/entries", entryForm(incomeCategory, map[string]string{"kind": "expense"})).AssertRedirectBackWithErrors("category_id")
	acting.Post("/entries", entryForm(expenseCategory, map[string]string{"category_id": "999999"})).AssertRedirectBackWithErrors("category_id")
	acting.Put(fmt.Sprintf("/entries/%d", entry.ID), entryForm(rivalCategory, nil)).AssertRedirectBackWithErrors("category_id")
	acting.Put(fmt.Sprintf("/entries/%d", entry.ID), entryForm(incomeCategory, nil)).AssertRedirectBackWithErrors("category_id")

	client.AssertDatabaseCount("ledger_entries", 1)
	client.AssertDatabaseHas("ledger_entries", db.Values{"id": entry.ID, "category_id": expenseCategory.ID})
}

func TestAnotherUsersEntryIsNotFoundAndUnchanged(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", owner))
	intruderCategory := client.Create(factories.Category.For("user", intruder))
	entry := client.Create(factories.LedgerEntry.For("user", owner).For("category", category))
	path := fmt.Sprintf("/entries/%d", entry.ID)
	acting := client.ActingAs(&intruder).From("/entries")

	acting.Get(path + "/edit").AssertNotFound()
	acting.Put(path, entryForm(intruderCategory, map[string]string{"description": "Hijacked"})).AssertNotFound()
	acting.Put(path, entryForm(intruderCategory, map[string]string{"amount": "0"})).AssertNotFound()
	acting.Delete(path).AssertNotFound()

	client.AssertDatabaseCount("ledger_entries", 1)
	client.AssertDatabaseHas("ledger_entries", db.Values{"id": entry.ID, "user_id": owner.ID, "category_id": category.ID})
	client.AssertDatabaseMissing("ledger_entries", db.Values{"description": "Hijacked"})
}

func TestDeletingACategoryInUseIsRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	client.Create(factories.LedgerEntry.For("user", user).For("category", category))

	client.ActingAs(&user).From("/categories").Delete(fmt.Sprintf("/categories/%d", category.ID)).
		AssertRedirectBack().
		AssertSessionHas("error", "ลบไม่ได้ หมวดหมู่นี้มีรายการใช้อยู่")

	client.AssertModelExists(&category)
}

func TestTheCategoryIndexShowsTheEntryCount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	used := client.Create(factories.Category.For("user", user), categoryNamed(models.KindExpense, "A used"))
	client.Create(factories.Category.For("user", user), categoryNamed(models.KindExpense, "B unused"))
	client.CreateMany(2, factories.LedgerEntry.For("user", user).For("category", used))

	client.ActingAs(&user).Get("/categories").
		AssertInertia("Categories/Index").
		AssertProp("expense.0.name", "A used").
		AssertProp("expense.0.entries_count", 2).
		AssertProp("expense.1.entries_count", 0)
}

func TestADateBeforeTheYear2000IsInvalid(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	acting := client.ActingAs(&user).From("/entries/create")

	acting.Post("/entries", entryForm(category, map[string]string{"entry_date": "1999-12-31"})).
		AssertRedirectBackWithErrors("entry_date")
	client.AssertDatabaseEmpty("ledger_entries")

	acting.Post("/entries", entryForm(category, map[string]string{"entry_date": "2000-01-01"})).AssertRedirect("/entries")
	client.AssertDatabaseCount("ledger_entries", 1)
}

func TestOnlyOwnCategoriesAreOfferedOnTheEntryPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	own := client.Create(factories.Category.For("user", user), categoryNamed(models.KindExpense, "Rent"))
	client.Create(factories.Category.For("user", user), categoryNamed(models.KindIncome, "Interest"))
	client.Create(factories.Category.For("user", other), categoryNamed(models.KindExpense, "Aaa rival"))
	client.Create(factories.Category.For("user", other), categoryNamed(models.KindIncome, "Aaa rival income"))
	entry := client.Create(factories.LedgerEntry.For("user", user).For("category", own))
	acting := client.ActingAs(&user)

	acting.Get("/entries/create").
		AssertProp("categories.0.name", "Rent").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("categories", 1) })
	acting.Get("/entries/create?kind=income").
		AssertProp("categories.0.name", "Interest").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("categories", 1) })
	acting.Get(fmt.Sprintf("/entries/%d/edit", entry.ID)).
		AssertProp("categories.0.name", "Rent").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("categories", 1) })
	acting.Get("/entries").
		AssertProp("categories.0.name", "Rent").
		AssertProp("categories.1.name", "Interest").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("categories", 2) })
}

func TestThePaginationLinksKeepTheFilters(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	category := client.Create(factories.Category.For("user", user))
	for range 21 {
		client.Create(factories.LedgerEntry.For("user", user).For("category", category), entryOn("2026-01-15", models.KindExpense))
	}

	links := client.ActingAs(&user).
		Get(fmt.Sprintf("/entries?kind=expense&month=2026-01&category_id=%d", category.ID)).
		AssertProp("entries.total", 21).
		Prop[[]struct {
		URL *string `json:"url"`
	}]("entries.links")

	var carried int
	for _, link := range links {
		if link.URL == nil || !strings.Contains(*link.URL, "page=2") {
			continue
		}
		carried++
		for _, want := range []string{"kind=expense", "month=2026-01", fmt.Sprintf("category_id=%d", category.ID)} {
			if !strings.Contains(*link.URL, want) {
				t.Fatalf("next-page link %q lacks %s", *link.URL, want)
			}
		}
	}
	if carried == 0 {
		t.Fatalf("links %v: no link to page 2", links)
	}
}
