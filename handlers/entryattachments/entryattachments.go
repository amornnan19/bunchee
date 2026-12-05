package entryattachments

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

// Show serves the entry's file to its owner. The path comes only from the row.
func Show(r *web.Request) *web.Response {
	entry, err := model.Related[models.LedgerEntry](models.CurrentUser(r), "ledger_entries").FromRoute(r, "entry")
	if err != nil {
		return web.Fail(err)
	}
	if entry.AttachmentPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *entry.AttachmentPath).WithHeader("Cache-Control", "private, no-store")
}
