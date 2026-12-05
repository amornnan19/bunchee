package entries

import (
	"context"
	"net/url"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Kind       string `json:"kind"`
	Month      string `json:"month"`
	CategoryID int64  `json:"category_id"`
}

type CreateFilters struct {
	Kind string `json:"kind"`
}

// SaveEntry is the body of both Store and Update. Only Store reads Kind. Amounts are never sent as totals: the
// server computes Total from Amount and VATAmount.
type SaveEntry struct {
	Kind              models.EntryKind `json:"kind"`
	CategoryID        int64            `json:"category_id"`
	EntryDate         date.Date        `json:"entry_date"`
	Description       string           `json:"description"`
	Counterparty      *string          `json:"counterparty"`
	CounterpartyTaxID *string          `json:"counterparty_tax_id"`
	Amount            numeric.Decimal  `json:"amount"`
	VATAmount         numeric.Decimal  `json:"vat_amount"`
	WithholdingAmount numeric.Decimal  `json:"withholding_amount"`
}

func (f *SaveEntry) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Kind, rule.When(r.Method == "POST", rule.Required, rule.In(models.KindExpense, models.KindIncome))),
		rule.Field(&f.CategoryID, rule.Required),
		rule.Field(&f.EntryDate, rule.Required),
		rule.Field(&f.Description, rule.Required, rule.Max(500)),
		rule.Field(&f.Counterparty, rule.Max(255)),
		rule.Field(&f.CounterpartyTaxID, rule.Digits(13)),
		rule.Field(&f.Amount, rule.Required, rule.DecimalBetween(0, 2), rule.Min(0.01), rule.Max(999999999)),
		rule.Field(&f.VATAmount, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(999999999)),
		rule.Field(&f.WithholdingAmount, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(999999999)),
	), nil
}

func (f *SaveEntry) total() numeric.Decimal {
	return f.Amount.Add(f.VATAmount)
}

func (f *SaveEntry) values() db.Values {
	return db.Values{
		"category_id":         f.CategoryID,
		"entry_date":          f.EntryDate,
		"description":         f.Description,
		"counterparty":        f.Counterparty,
		"counterparty_tax_id": f.CounterpartyTaxID,
		"amount":              f.Amount,
		"vat_amount":          f.VATAmount,
		"withholding_amount":  f.WithholdingAmount,
		"total":               f.total(),
	}
}

// problem returns a validation response for what the form's rules can't see, or nil. kind is the entry's own kind.
func (f *SaveEntry) problem(r *web.Request, kind models.EntryKind) (*web.Response, error) {
	// Not rule.TodayOrBefore, which compares in UTC.
	if f.EntryDate.After(actions.Today(r)) {
		return web.Invalid("entry_date", "วันที่ต้องไม่เกินวันนี้"), nil
	}
	if f.VATAmount.Cmp(f.Amount) > 0 {
		return web.Invalid("vat_amount", beforeVAT), nil
	}
	if f.WithholdingAmount.Cmp(f.Amount) > 0 {
		return web.Invalid("withholding_amount", beforeVAT), nil
	}

	_, err := model.Related[models.Category](models.CurrentUser(r), "categories").
		WhereEq("id", f.CategoryID).
		WhereEq("kind", kind).
		First(r)
	if db.IsNotFound(err) {
		return web.Invalid("category_id", "เลือกหมวดหมู่"), nil
	}

	return nil, err
}

const beforeVAT = "ต้องไม่เกินยอดก่อน VAT"

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Kind != string(models.KindExpense) && filters.Kind != string(models.KindIncome) {
		filters.Kind = ""
	}
	first, err := date.Parse(filters.Month + "-01")
	if err != nil || first.Format("2006-01") != filters.Month {
		filters.Month = ""
	}

	user := models.CurrentUser(r)
	entries, err := model.Related[models.LedgerEntry](user, "ledger_entries").
		With("category").
		When(filters.Kind != "", func(q *model.Builder[models.LedgerEntry]) *model.Builder[models.LedgerEntry] {
			return q.WhereEq("kind", filters.Kind)
		}).
		When(filters.Month != "", func(q *model.Builder[models.LedgerEntry]) *model.Builder[models.LedgerEntry] {
			return q.WhereBetween("entry_date", first, first.AddMonths(1).AddDays(-1))
		}).
		When(filters.CategoryID > 0, func(q *model.Builder[models.LedgerEntry]) *model.Builder[models.LedgerEntry] {
			return q.WhereEq("category_id", filters.CategoryID)
		}).
		OrderByDesc("entry_date").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := categoryOptions(r, user)
	if err != nil {
		return web.Fail(err)
	}

	categoryID := ""
	if filters.CategoryID > 0 {
		categoryID = strconv.FormatInt(filters.CategoryID, 10)
	}

	return inertia.Render("Entries/Index", inertia.Props{
		"entries":    entries.Appends(url.Values{"kind": {filters.Kind}, "month": {filters.Month}, "category_id": {categoryID}}),
		"filters":    filters,
		"categories": categories,
	})
}

func Create(r *web.Request) *web.Response {
	filters, err := r.Query[CreateFilters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Kind != string(models.KindIncome) {
		filters.Kind = string(models.KindExpense)
	}

	categories, err := model.Related[models.Category](models.CurrentUser(r), "categories").
		WhereEq("kind", filters.Kind).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Entries/Create", inertia.Props{
		"kind":       filters.Kind,
		"categories": categories,
		"today":      actions.Today(r),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveEntry]()
	if err != nil {
		return web.Fail(err)
	}
	problem, err := form.problem(r, form.Kind)
	if err != nil {
		return web.Fail(err)
	}
	if problem != nil {
		return problem
	}

	entry := models.LedgerEntry{
		Kind:              form.Kind,
		CategoryID:        form.CategoryID,
		EntryDate:         form.EntryDate,
		Description:       form.Description,
		Counterparty:      form.Counterparty,
		CounterpartyTaxID: form.CounterpartyTaxID,
		Amount:            form.Amount,
		VATAmount:         form.VATAmount,
		WithholdingAmount: form.WithholdingAmount,
		Total:             form.total(),
	}
	if err := model.CreateRelated(r, models.CurrentUser(r), "ledger_entries", &entry); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/entries").With("status", "บันทึกรายการแล้ว")
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	entry, err := model.Related[models.LedgerEntry](user, "ledger_entries").FromRoute(r, "entry")
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Related[models.Category](user, "categories").
		WhereEq("kind", entry.Kind).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Entries/Edit", inertia.Props{"entry": entry, "categories": categories})
}

func Update(r *web.Request) *web.Response {
	entry, err := model.Related[models.LedgerEntry](models.CurrentUser(r), "ledger_entries").FromRoute(r, "entry")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveEntry]()
	if err != nil {
		return web.Fail(err)
	}
	problem, err := form.problem(r, entry.Kind)
	if err != nil {
		return web.Fail(err)
	}
	if problem != nil {
		return problem
	}

	if err := model.Update(r, &entry, form.values()); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/entries").With("status", "บันทึกรายการแล้ว")
}

func Destroy(r *web.Request) *web.Response {
	entry, err := model.Related[models.LedgerEntry](models.CurrentUser(r), "ledger_entries").FromRoute(r, "entry")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return model.Delete(ctx, &entry)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/entries").With("status", "ลบรายการแล้ว")
}

// categoryOptions is every category of the user, for the filter select.
func categoryOptions(r *web.Request, user *models.User) ([]models.Category, error) {
	return model.Related[models.Category](user, "categories").
		OrderBy("kind").
		OrderBy("name").
		OrderBy("id").
		Get(r)
}
