package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Customer makes a customer with only a name, with a user of its own.
var Customer = factory.New(func(fake *factory.Faker) models.Customer {
	return models.Customer{Name: fake.Company()}
}).For("user", User)
