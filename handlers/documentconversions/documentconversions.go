package documentconversions

import (
	"errors"
	"fmt"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	source, err := model.Related[models.Document](user, "documents").FromRoute(r, "document")
	if err != nil {
		return web.Fail(err)
	}

	doc, err := actions.ConvertDocument(r, user, source.ID)
	if errors.Is(err, actions.ErrNotConvertible) {
		return web.Back().With("status", "ออกเอกสารต่อไม่ได้ เอกสารนี้ปิดหรือยกเลิกแล้ว")
	}
	if err != nil {
		return web.Fail(err)
	}

	status := "ออกใบแจ้งหนี้แล้ว"
	if doc.Type == models.Receipt {
		status = "ออกใบเสร็จแล้ว"
	}

	return web.Redirect(fmt.Sprintf("/documents/%d", doc.ID)).With("status", status)
}
