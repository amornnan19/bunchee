package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// Document makes an open, non-VAT invoice with no items and zero totals. Its user and customer are made for it;
// pass both with For when they must belong together.
var Document = factory.New(func(fake *factory.Faker) models.Document {
	zero := numeric.FromInt(0)

	return models.Document{
		Type:      models.Invoice,
		Status:    models.StatusOpen,
		Number:    "INV-" + fake.Alphanumeric(12),
		IssueDate: date.Of(fake.Now()),
		Language:  "th",
		VATRate:   numeric.MustParse("7.00"),
		Subtotal:  zero,
		VATAmount: zero,
		Total:     zero,
		Seller:    db.NewJSON(models.Party{Name: fake.Company(), Address: fake.StreetAddress(), BranchCode: "00000"}),
		Buyer:     db.NewJSON(models.Party{Name: fake.Company(), Address: fake.StreetAddress()}),
	}
}).For("user", User).For("customer", Customer)

// DocumentItem makes a single item of one unit at 100.00, with a document of its own.
var DocumentItem = factory.New(func(fake *factory.Faker) models.DocumentItem {
	return models.DocumentItem{
		Position:    1,
		Description: fake.Words(3),
		Quantity:    numeric.FromInt(1),
		UnitPrice:   numeric.MustParse("100.00"),
		Amount:      numeric.MustParse("100.00"),
	}
}).For("document", Document)
