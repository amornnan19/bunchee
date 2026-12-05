package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// LedgerEntry makes an expense of 100.00 with no VAT or withholding, dated today. Its user and category are made
// for it; pass both with For when they must belong together, and a matching kind.
var LedgerEntry = factory.New(func(fake *factory.Faker) models.LedgerEntry {
	return models.LedgerEntry{
		Kind:              models.KindExpense,
		EntryDate:         date.Of(fake.Now()),
		Description:       fake.Words(3),
		Amount:            numeric.MustParse("100.00"),
		VATAmount:         numeric.FromInt(0),
		WithholdingAmount: numeric.FromInt(0),
		Total:             numeric.MustParse("100.00"),
	}
}).For("user", User).For("category", Category)
