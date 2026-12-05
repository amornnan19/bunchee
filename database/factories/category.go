package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Category makes an expense category with a name of its own, with a user of its own.
var Category = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{Kind: models.KindExpense, Name: "Category " + fake.Alphanumeric(12)}
}).For("user", User)
