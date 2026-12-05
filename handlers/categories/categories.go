package categories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const duplicateName = "มีหมวดหมู่ชื่อนี้แล้ว"

type StoreCategory struct {
	Kind models.EntryKind `json:"kind"`
	Name string           `json:"name"`
}

func (f *StoreCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.KindExpense, models.KindIncome)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

// RenameCategory is the body of Update. The kind of a category never changes.
type RenameCategory struct {
	Name string `json:"name"`
}

func (f *RenameCategory) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

func Index(r *web.Request) *web.Response {
	categories, err := model.Related[models.Category](models.CurrentUser(r), "categories").
		WithCount("entries").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	expense := []models.Category{}
	income := []models.Category{}
	for _, category := range categories {
		if category.Kind == models.KindIncome {
			income = append(income, category)
		} else {
			expense = append(expense, category)
		}
	}

	return inertia.Render("Categories/Index", inertia.Props{"expense": expense, "income": income})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCategory]()
	if err != nil {
		return web.Fail(err)
	}

	category := models.Category{Kind: form.Kind, Name: form.Name}
	err = db.Transaction(r, func(ctx context.Context) error {
		return model.CreateRelated(ctx, models.CurrentUser(r), "categories", &category)
	})
	if db.FailureOf(err) == db.UniqueViolation {
		return web.Invalid("name", duplicateName)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/categories").With("status", "เพิ่มหมวดหมู่แล้ว")
}

func Update(r *web.Request) *web.Response {
	category, err := model.Related[models.Category](models.CurrentUser(r), "categories").FromRoute(r, "category")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RenameCategory]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return model.Update(ctx, &category, db.Values{"name": form.Name})
	})
	if db.FailureOf(err) == db.UniqueViolation {
		return web.Invalid("name", duplicateName)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/categories").With("status", "บันทึกหมวดหมู่แล้ว")
}

func Destroy(r *web.Request) *web.Response {
	category, err := model.Related[models.Category](models.CurrentUser(r), "categories").FromRoute(r, "category")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return model.Delete(ctx, &category)
	})
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return web.Back().With("error", "ลบไม่ได้ หมวดหมู่นี้มีรายการใช้อยู่")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/categories").With("status", "ลบหมวดหมู่แล้ว")
}
