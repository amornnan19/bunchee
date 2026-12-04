package business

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

type UpdateBusiness struct {
	Name          string  `json:"name"`
	Address       string  `json:"address"`
	TaxID         *string `json:"tax_id"`
	BranchCode    string  `json:"branch_code"`
	Phone         *string `json:"phone"`
	Email         *string `json:"email" transform:"lowercase"`
	VATRegistered bool    `json:"vat_registered"`
}

func (f *UpdateBusiness) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Address, rule.Required, rule.Max(1000)),
		rule.Field(&f.TaxID, rule.When(f.VATRegistered, rule.Required), rule.Digits(13)),
		rule.Field(&f.BranchCode, rule.Required, rule.Digits(5)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Email, rule.Email),
	)
}

func Edit(r *web.Request) *web.Response {
	business, err := model.Related[models.Business](models.CurrentUser(r), "business").First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if db.IsNotFound(err) {
		business = models.Business{BranchCode: "00000"}
	}

	return inertia.Render("Business/Edit", inertia.Props{"business": business})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateBusiness]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		_, _, err := model.UpdateOrCreate[models.Business](ctx,
			db.Values{"user_id": user.ID},
			db.Values{
				"name":           form.Name,
				"address":        form.Address,
				"tax_id":         form.TaxID,
				"branch_code":    form.BranchCode,
				"phone":          form.Phone,
				"email":          form.Email,
				"vat_registered": form.VATRegistered,
			},
		)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "บันทึกข้อมูลกิจการแล้ว")
}
