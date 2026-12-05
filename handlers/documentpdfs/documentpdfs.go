package documentpdfs

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	doc, err := model.Related[models.Document](models.CurrentUser(r), "documents").FromRoute(r, "document")
	if err != nil {
		return web.Fail(err)
	}

	doc.Items, err = model.Query[models.DocumentItem]().WhereEq("document_id", doc.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	path, err := actions.RenderDocumentPDF(r, doc)
	if errors.Is(err, actions.ErrPDFNotConfigured) {
		return web.Text("PDF is not configured").WithStatus(http.StatusServiceUnavailable)
	}
	if err != nil {
		return web.Fail(err)
	}
	r.OnFinish(func() { os.RemoveAll(filepath.Dir(path)) })

	return web.Download(path, doc.Number+".pdf")
}
