package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	today := actions.Today(r)

	open := func(typ models.DocumentType) *model.Builder[models.Document] {
		return model.Related[models.Document](user, "documents").
			WhereEq("type", typ).
			WhereEq("status", models.StatusOpen)
	}

	openQuotations, err := open(models.Quotation).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	openInvoices, err := open(models.Invoice).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	openInvoiceTotal, err := db.SelectOne[numeric.Decimal](r,
		"select coalesce(sum(total), 0) from documents where user_id = ? and type = ? and status = ?",
		user.ID, models.Invoice, models.StatusOpen)
	if err != nil {
		return web.Fail(err)
	}

	months, err := actions.MonthlySummary(r, user.ID, today.Year)
	if err != nil {
		return web.Fail(err)
	}
	thisMonth := months[today.Month-1]

	return inertia.Render("Dashboard", inertia.Props{
		"open_quotations":    openQuotations,
		"open_invoices":      openInvoices,
		"open_invoice_total": openInvoiceTotal,
		"month_income":       thisMonth.Receipts.Add(thisMonth.OtherIncome),
		"month_expenses":     thisMonth.Expenses,
		"month_net":          thisMonth.Net,
	})
}
