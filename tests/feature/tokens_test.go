package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanLogInAndUseTheirToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	res := client.PostJSON("/api/login", map[string]any{
		"email":       user.Email,
		"password":    "password",
		"device_name": "iPhone",
	}).
		AssertCreated().
		AssertJSONPath("user.email", user.Email).
		AssertJSONMissingPath("user.password")

	client.AssertDatabaseHas("access_tokens", db.Values{"user_id": user.ID, "name": "iPhone"})
	client.WithToken(res.JSON[issuedToken]().Token).GetJSON("/api/user").AssertOK().AssertJSONPath("id", user.ID)
}

func TestLoginRejectsAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{
		"email":       user.Email,
		"password":    "wrong-password",
		"device_name": "iPhone",
	}).AssertInvalid("email")

	client.AssertDatabaseCount("access_tokens", 0)
}

func TestLoginIsThrottledAfterFiveFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	attempt := func(password string) map[string]any {
		return map[string]any{"email": user.Email, "password": password, "device_name": "iPhone"}
	}

	for range 5 {
		client.PostJSON("/api/login", attempt("wrong-password")).AssertInvalid("email")
	}

	client.PostJSON("/api/login", attempt("password")).AssertTooManyRequests()
}

func TestGuestsAndUnknownTokensAreUnauthenticated(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/user").AssertUnauthorized()
	client.WithToken("not-a-real-token").GetJSON("/api/user").AssertUnauthorized()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := issueToken(t, client, &user)

	client.WithToken(token).PostJSON("/api/logout", nil).AssertNoContent()

	client.WithToken(token).GetJSON("/api/user").AssertUnauthorized()
}

type issuedToken struct {
	Token string `json:"token"`
}

func issueToken(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()

	token, err := actions.IssueToken(client.Context(), user, "Test device")
	if err != nil {
		t.Fatal(err)
	}

	return token
}
