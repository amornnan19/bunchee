package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestRegisteringCreatesAUserAndSignsThemIn(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Somchai"},
		"email":                 {"Somchai@Example.com"},
		"password":              {"correct horse"},
		"password_confirmation": {"correct horse"},
	}).AssertRedirectToRoute("dashboard")

	client.AssertDatabaseHas("users", db.Values{"name": "Somchai", "email": "somchai@example.com"})

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard").AssertAuthenticated()
}

func TestRegisteringWithATakenEmailInAnotherCaseIsInvalid(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Somchai"},
		"email":                 {strings.ToUpper(user.Email)},
		"password":              {"correct horse"},
		"password_confirmation": {"correct horse"},
	}).AssertRedirectBackWithErrors("email")

	client.WithoutRedirects().Get("/dashboard").AssertGuest()
}

func TestRegisteringWithAShortPasswordIsInvalid(t *testing.T) {
	client := tests.New(t)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Somchai"},
		"email":                 {"somchai@example.com"},
		"password":              {"short"},
		"password_confirmation": {"short"},
	}).AssertRedirectBackWithErrors("password")

	client.AssertDatabaseMissing("users", db.Values{"email": "somchai@example.com"})
}

func TestRegisteringWithAMismatchedConfirmationIsInvalid(t *testing.T) {
	client := tests.New(t)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Somchai"},
		"email":                 {"somchai@example.com"},
		"password":              {"correct horse"},
		"password_confirmation": {"battery staple"},
	}).AssertRedirectBackWithErrors("password")

	client.AssertDatabaseMissing("users", db.Values{"email": "somchai@example.com"})
}

func TestLoggingIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectToRoute("dashboard")

	client.Get("/dashboard").AssertOK().AssertAuthenticatedAs(&user)
}

func TestLoggingInWithAWrongPasswordFails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("email")

	client.WithoutRedirects().Get("/dashboard").AssertGuest()
}

func TestLoggingOutEndsTheSession(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})
	client.Get("/dashboard").AssertOK()

	client.Post("/logout", nil).AssertRedirect("/")

	client.WithoutRedirects().Get("/dashboard").AssertGuest()
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Get("/dashboard").AssertRedirect("/login")
}

func TestSignedInUsersAreSentAwayFromTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithoutRedirects().Get("/login").AssertRedirectToRoute("dashboard")
}
