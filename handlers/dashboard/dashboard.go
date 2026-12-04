package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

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

	return inertia.Render("Dashboard", inertia.Props{
		"open_quotations":    openQuotations,
		"open_invoices":      openInvoices,
		"open_invoice_total": openInvoiceTotal,
	})
}
