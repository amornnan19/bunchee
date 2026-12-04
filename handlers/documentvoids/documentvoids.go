package documentvoids

import (
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	doc, err := model.Related[models.Document](user, "documents").FromRoute(r, "document")
	if err != nil {
		return web.Fail(err)
	}

	err = actions.VoidDocument(r, user, doc.ID)
	if errors.Is(err, actions.ErrNotVoidable) {
		return web.Back().With("status", "ยกเลิกไม่ได้ เอกสารนี้ถูกนำไปออกเอกสารต่อแล้ว")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "ยกเลิกเอกสารแล้ว")
}
