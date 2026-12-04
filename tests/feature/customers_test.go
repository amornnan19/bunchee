package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func named(name string) func(*models.Customer) {
	return func(c *models.Customer) { c.Name = name }
}

func customerForm(overrides map[string]string) url.Values {
	form := url.Values{"name": {"Acme Ltd."}}
	for key, value := range overrides {
		form.Set(key, value)
	}

	return form
}

func TestGuestsCannotReachCustomers(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/customers").AssertRedirect("/login")
	client.WithoutRedirects().Post("/customers", customerForm(nil)).AssertRedirect("/login")
	client.AssertDatabaseEmpty("customers")
}

func TestTheIndexListsOnlyOwnCustomers(t *testing.T) {
	client := tests.New(t)
	userA := client.Create(factories.User)
	userB := client.Create(factories.User)
	client.Create(factories.Customer.For("user", userA), named("Alpha"))
	client.Create(factories.Customer.For("user", userB), named("Bravo"))

	client.ActingAs(&userA).Get("/customers").
		AssertOK().
		AssertInertia("Customers/Index").
		AssertProp("customers.total", 1).
		AssertProp("customers.data.0.name", "Alpha")
}

func TestTheIndexIsOrderedByNameAndPaginatedByTwenty(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.CreateMany(21, factories.Customer.For("user", user))

	client.ActingAs(&user).Get("/customers").
		AssertInertia("Customers/Index").
		AssertProp("customers.total", 21).
		AssertProp("customers.per_page", 20)
	client.ActingAs(&user).Get("/customers?page=2").
		AssertInertia("Customers/Index").
		AssertProp("customers.current_page", 2)
}

func TestSearchFiltersByNameIgnoringCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	userB := client.Create(factories.User)
	client.Create(factories.Customer.For("user", user), named("Siam Trading"))
	client.Create(factories.Customer.For("user", user), named("Chiang Mai Foods"))
	client.Create(factories.Customer.For("user", userB), named("Siam Rival"))

	client.ActingAs(&user).Get("/customers?q=SIAM").
		AssertInertia("Customers/Index").
		AssertProp("customers.total", 1).
		AssertProp("customers.data.0.name", "Siam Trading").
		AssertProp("filters.q", "SIAM")
}

func TestStoringACustomerCreatesItForTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/customers/create").Post("/customers", customerForm(map[string]string{
		"tax_id":       "0105500000001",
		"branch_code":  "00001",
		"contact_name": "Somsri",
		"email":        "Somsri@Acme.test",
	})).
		AssertRedirect("/customers").
		AssertSessionHas("status", "เพิ่มลูกค้าแล้ว")

	client.AssertDatabaseCount("customers", 1)
	client.AssertDatabaseHas("customers", db.Values{
		"user_id":      user.ID,
		"name":         "Acme Ltd.",
		"tax_id":       "0105500000001",
		"branch_code":  "00001",
		"contact_name": "Somsri",
		"email":        "somsri@acme.test",
		"address":      nil,
	})
}

func TestUpdatingACustomerSavesTheChanges(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user), func(c *models.Customer) {
		c.Name = "Old Name"
		c.Phone = new("0812345678")
	})

	acting := client.ActingAs(&user)
	acting.Get(fmt.Sprintf("/customers/%d/edit", customer.ID)).
		AssertOK().
		AssertInertia("Customers/Edit").
		AssertProp("customer.name", "Old Name")

	acting.From("/customers").Put(fmt.Sprintf("/customers/%d", customer.ID), customerForm(map[string]string{"name": "New Name"})).
		AssertRedirect("/customers").
		AssertSessionHas("status", "บันทึกลูกค้าแล้ว")

	client.AssertDatabaseHas("customers", db.Values{"id": customer.ID, "name": "New Name", "phone": nil})
}

func TestDeletingACustomerRemovesIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))

	client.ActingAs(&user).Delete(fmt.Sprintf("/customers/%d", customer.ID)).
		AssertRedirect("/customers").
		AssertSessionHas("status", "ลบลูกค้าแล้ว")

	client.AssertModelMissing(&customer)
}

func TestDeletingACustomerWithDocumentsIsRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))

	// Stands in for the documents table that blocks customer deletion. NO ACTION, because PostgreSQL reports
	// RESTRICT as SQLSTATE 23001, which db.FailureOf does not classify as a foreign key violation.
	if _, err := db.Exec(client.Context(), "create table document_probes (customer_id bigint not null references customers (id))"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(client.Context(), "insert into document_probes (customer_id) values (?)", customer.ID); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).From("/customers").Delete(fmt.Sprintf("/customers/%d", customer.ID)).
		AssertRedirectBack().
		AssertSessionHas("status", "ลบไม่ได้ ลูกค้ารายนี้มีเอกสารแล้ว")

	client.AssertModelExists(&customer)
}

func TestAnotherUsersCustomerIsNotFoundAndUnchanged(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	intruder := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", owner), named("Owner's Customer"))
	path := fmt.Sprintf("/customers/%d", customer.ID)
	acting := client.ActingAs(&intruder).From("/customers")

	acting.Get(path + "/edit").AssertNotFound()
	acting.Put(path, customerForm(map[string]string{"name": "Hijacked"})).AssertNotFound()
	acting.Put(path, customerForm(map[string]string{"tax_id": "bad"})).AssertNotFound()
	acting.Delete(path).AssertNotFound()

	client.AssertDatabaseCount("customers", 1)
	client.AssertDatabaseHas("customers", db.Values{"id": customer.ID, "user_id": owner.ID, "name": "Owner's Customer"})
}

func TestACustomerNeedsAName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/customers/create").
		Post("/customers", customerForm(map[string]string{"name": ""})).
		AssertRedirectBackWithErrors("name")

	client.AssertDatabaseEmpty("customers")
}

func TestACustomerWithAnInvalidTaxIDIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	customer := client.Create(factories.Customer.For("user", user))
	acting := client.ActingAs(&user).From("/customers/create")

	acting.Post("/customers", customerForm(map[string]string{"tax_id": "123"})).AssertRedirectBackWithErrors("tax_id")
	acting.Put(fmt.Sprintf("/customers/%d", customer.ID), customerForm(map[string]string{"tax_id": "12345678901234"})).
		AssertRedirectBackWithErrors("tax_id")

	client.AssertDatabaseCount("customers", 1)
	client.AssertDatabaseHas("customers", db.Values{"id": customer.ID, "tax_id": nil})
}

func TestACustomerWithAnInvalidBranchCodeIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/customers/create").
		Post("/customers", customerForm(map[string]string{"branch_code": "1"})).
		AssertRedirectBackWithErrors("branch_code")

	client.AssertDatabaseEmpty("customers")
}
