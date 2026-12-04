package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Business makes a business that is not VAT registered, with a user of its own.
var Business = factory.New(func(fake *factory.Faker) models.Business {
	return models.Business{
		Name:    fake.Company(),
		Address: fake.StreetAddress(),
	}
}).For("user", User)
