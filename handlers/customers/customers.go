package customers

import (
	"context"
	"net/url"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Q string `json:"q"`
}

type SaveCustomer struct {
	Name        string  `json:"name"`
	Address     *string `json:"address"`
	TaxID       *string `json:"tax_id"`
	BranchCode  *string `json:"branch_code"`
	ContactName *string `json:"contact_name"`
	Email       *string `json:"email" transform:"lowercase"`
	Phone       *string `json:"phone"`
}

func (f *SaveCustomer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Address, rule.Max(1000)),
		rule.Field(&f.TaxID, rule.Digits(13)),
		rule.Field(&f.BranchCode, rule.Digits(5)),
		rule.Field(&f.ContactName, rule.Max(255)),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.Phone, rule.Max(50)),
	)
}

func (f *SaveCustomer) values() db.Values {
	return db.Values{
		"name":         f.Name,
		"address":      f.Address,
		"tax_id":       f.TaxID,
		"branch_code":  f.BranchCode,
		"contact_name": f.ContactName,
		"email":        f.Email,
		"phone":        f.Phone,
	}
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	customers, err := model.Related[models.Customer](models.CurrentUser(r), "customers").
		When(filters.Q != "", func(q *model.Builder[models.Customer]) *model.Builder[models.Customer] {
			return q.WhereGroup(func(q *model.Builder[models.Customer]) *model.Builder[models.Customer] {
				return q.WhereLike("name", "%"+filters.Q+"%", false)
			})
		}).
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Index", inertia.Props{
		"customers": customers.Appends(url.Values{"q": {filters.Q}}),
		"filters":   filters,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Customers/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SaveCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	customer := models.Customer{
		Name:        form.Name,
		Address:     form.Address,
		TaxID:       form.TaxID,
		BranchCode:  form.BranchCode,
		ContactName: form.ContactName,
		Email:       form.Email,
		Phone:       form.Phone,
	}
	if err := model.CreateRelated(r, models.CurrentUser(r), "customers", &customer); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/customers").With("status", "เพิ่มลูกค้าแล้ว")
}

func Edit(r *web.Request) *web.Response {
	customer, err := model.Related[models.Customer](models.CurrentUser(r), "customers").FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Customers/Edit", inertia.Props{"customer": customer})
}

func Update(r *web.Request) *web.Response {
	customer, err := model.Related[models.Customer](models.CurrentUser(r), "customers").FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SaveCustomer]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &customer, form.values()); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/customers").With("status", "บันทึกลูกค้าแล้ว")
}

func Destroy(r *web.Request) *web.Response {
	customer, err := model.Related[models.Customer](models.CurrentUser(r), "customers").FromRoute(r, "customer")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return model.Delete(ctx, &customer)
	})
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return web.Back().With("status", "ลบไม่ได้ ลูกค้ารายนี้มีเอกสารแล้ว")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/customers").With("status", "ลบลูกค้าแล้ว")
}
