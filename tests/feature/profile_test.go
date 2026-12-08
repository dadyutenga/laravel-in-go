package feature_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanSeeTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).GetJSON("/api/user").
		AssertOK().
		AssertJSONPath("email", user.Email).
		AssertJSONMissingPath("password").
		AssertJSONMissingPath("remember_token")
}

func TestUsersCanRenameThemselves(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/user", map[string]any{"name": "New Name", "email": user.Email}).
		AssertOK().
		AssertJSONPath("name", "New Name")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "New Name"})
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
	emails.AssertNotSent[auth.VerificationEmail]()
}

func TestChangingTheEmailRequiresVerifyingItAgain(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/user", map[string]any{"name": user.Name, "email": "New@Example.com"}).
		AssertOK().
		AssertJSONPath("email", "new@example.com").
		AssertJSONPath("email_verified_at", nil)

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "new@example.com", "email_verified_at": nil})
	emails.AssertQueued(func(_ auth.VerificationEmail, email mail.QueuedEmail) bool {
		return email.HasTo("new@example.com")
	})
}

func TestTheEmailMustNotBelongToAnotherUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/user", map[string]any{"name": user.Name, "email": other.Email}).
		AssertInvalid("email")
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := issueToken(t, client, &user)

	client.WithToken(token).DeleteJSON("/api/user", map[string]any{"password": "password"}).AssertNoContent()

	client.AssertModelMissing(&user)
	client.AssertDatabaseCount("access_tokens", 0)
}

func TestDeletingAnAccountRequiresThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/api/user", map[string]any{"password": "wrong-password"}).
		AssertInvalid("password")

	client.AssertModelExists(&user)
}

func TestSocialUsersCanDeleteTheirAccountWithoutAPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Social(social.Google, "google-123")))
	token := issueToken(t, client, &user)

	client.WithToken(token).DeleteJSON("/api/user", nil).AssertNoContent()

	client.AssertModelMissing(&user)
	client.AssertDatabaseCount("access_tokens", 0)
}
