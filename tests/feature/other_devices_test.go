package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanLogOutTheirOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	current := client.WithToken(issueToken(t, client, &user))
	other := client.WithToken(issueToken(t, client, &user))

	current.DeleteJSON("/api/user/other-devices", map[string]any{"password": "password"}).AssertNoContent()

	current.GetJSON("/api/user").AssertOK()
	other.GetJSON("/api/user").AssertUnauthorized()
}

func TestLoggingOutOtherDevicesRequiresThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	current := client.WithToken(issueToken(t, client, &user))
	other := client.WithToken(issueToken(t, client, &user))

	current.DeleteJSON("/api/user/other-devices", map[string]any{"password": "wrong-password"}).
		AssertInvalid("password")

	other.GetJSON("/api/user").AssertOK()
}

func TestSocialUsersCanLogOutTheirOtherDevicesWithoutAPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Social(social.Google, "google-123")))
	current := client.WithToken(issueToken(t, client, &user))
	other := client.WithToken(issueToken(t, client, &user))

	current.DeleteJSON("/api/user/other-devices", nil).AssertNoContent()

	current.GetJSON("/api/user").AssertOK()
	other.GetJSON("/api/user").AssertUnauthorized()
}
