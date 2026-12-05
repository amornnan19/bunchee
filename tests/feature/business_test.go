package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func businessForm(overrides map[string]string) url.Values {
	form := url.Values{
		"name":        {"Bunchee Co."},
		"address":     {"1 Sukhumvit Rd, Bangkok"},
		"branch_code": {"00000"},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}

	return form
}

func TestGuestsCannotReachTheBusinessProfile(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/business/edit").AssertRedirect("/login")
	client.WithoutRedirects().Put("/business", businessForm(nil)).AssertRedirect("/login")
	client.AssertDatabaseEmpty("businesses")
}

func TestTheFirstSaveCreatesTheBusiness(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/business/edit").
		AssertOK().
		AssertInertia("Business/Edit").
		AssertProp("business.name", "").
		AssertProp("business.branch_code", "00000")

	client.ActingAs(&user).From("/business/edit").Put("/business", businessForm(map[string]string{
		"tax_id":         "0105500000001",
		"vat_registered": "1",
		"email":          "Info@Bunchee.test",
	})).
		AssertRedirectBackWithoutErrors().
		AssertSessionHas("status", "บันทึกข้อมูลกิจการแล้ว")

	client.AssertDatabaseCount("businesses", 1)
	client.AssertDatabaseHas("businesses", db.Values{
		"user_id":        user.ID,
		"name":           "Bunchee Co.",
		"tax_id":         "0105500000001",
		"branch_code":    "00000",
		"email":          "info@bunchee.test",
		"vat_registered": true,
		"vat_rate":       "7.00",
	})
}

func TestTheSecondSaveUpdatesTheSameBusiness(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	acting := client.ActingAs(&user).From("/business/edit")

	acting.Put("/business", businessForm(nil)).AssertRedirectBackWithoutErrors()
	acting.Put("/business", businessForm(map[string]string{"name": "Renamed Co."})).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseCount("businesses", 1)
	client.AssertDatabaseHas("businesses", db.Values{"user_id": user.ID, "name": "Renamed Co."})

	acting.Get("/business/edit").AssertInertia("Business/Edit").AssertProp("business.name", "Renamed Co.")
}

func TestAVatRegisteredBusinessNeedsATaxID(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/business/edit").
		Put("/business", businessForm(map[string]string{"vat_registered": "1"})).
		AssertRedirectBackWithErrors("tax_id")

	client.AssertDatabaseEmpty("businesses")
}

func TestABusinessThatIsNotVatRegisteredMayOmitTheTaxID(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/business/edit").
		Put("/business", businessForm(nil)).
		AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("businesses", db.Values{"user_id": user.ID, "tax_id": nil})
}

func TestATaxIDOfTwelveDigitsIsInvalid(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/business/edit").
		Put("/business", businessForm(map[string]string{"tax_id": "010550000000"})).
		AssertRedirectBackWithErrors("tax_id")

	client.AssertDatabaseEmpty("businesses")
}

func TestABranchCodeThatIsNotFiveDigitsIsInvalid(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/business/edit").
		Put("/business", businessForm(map[string]string{"branch_code": "0"})).
		AssertRedirectBackWithErrors("branch_code")

	client.AssertDatabaseEmpty("businesses")
}

func TestUsersNeverSeeAnotherUsersBusiness(t *testing.T) {
	client := tests.New(t)
	userA := client.Create(factories.User)
	userB := client.Create(factories.User)
	client.Create(factories.Business.For("user", userB), func(b *models.Business) { b.Name = "B Trading" })

	client.ActingAs(&userA).Get("/business/edit").
		AssertInertia("Business/Edit").
		AssertProp("business.name", "")

	client.ActingAs(&userB).Get("/business/edit").
		AssertInertia("Business/Edit").
		AssertProp("business.name", "B Trading")
}

func TestSavingNeverTouchesAnotherUsersBusiness(t *testing.T) {
	client := tests.New(t)
	userA := client.Create(factories.User)
	userB := client.Create(factories.User)
	client.Create(factories.Business.For("user", userB), func(b *models.Business) { b.Name = "B Trading" })

	client.ActingAs(&userA).From("/business/edit").Put("/business", businessForm(nil)).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseCount("businesses", 2)
	client.AssertDatabaseHas("businesses", db.Values{"user_id": userB.ID, "name": "B Trading"})
}
