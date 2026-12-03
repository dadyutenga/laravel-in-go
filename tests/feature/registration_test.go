package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestPeopleCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	res := client.PostJSON("/api/register", map[string]any{
		"name":                  "Taylor Otwell",
		"email":                 "Taylor@Example.com",
		"password":              "secret-password",
		"password_confirmation": "secret-password",
		"device_name":           "iPhone",
	}).
		AssertCreated().
		AssertJSONPath("user.email", "taylor@example.com").
		AssertJSONPath("user.email_verified_at", nil)

	client.AssertDatabaseHas("users", db.Values{"name": "Taylor Otwell", "email": "taylor@example.com"})
	client.WithToken(res.JSON[issuedToken]().Token).GetJSON("/api/user").AssertOK()

	emails.AssertQueued(func(m auth.VerificationEmail, email mail.QueuedEmail) bool {
		return email.HasTo("taylor@example.com") && strings.HasPrefix(m.URL, "http://frontend.test/email/verify/")
	})
}

func TestRegistrationRequiresAFreshEmailAndAConfirmedPassword(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.PostJSON("/api/register", map[string]any{
		"name":                  "Taylor Otwell",
		"email":                 existing.Email,
		"password":              "secret-password",
		"password_confirmation": "another-password",
		"device_name":           "iPhone",
	}).AssertInvalid("email", "password").AssertValid("name")

	client.AssertDatabaseCount("users", 1)
}
