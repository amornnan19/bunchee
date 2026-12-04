package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheWelcomePageRendersForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
}

func TestSignedInUsersAreSentFromTheWelcomePageToTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithoutRedirects().Get("/").AssertRedirectToRoute("dashboard")
}
