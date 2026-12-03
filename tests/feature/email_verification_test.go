package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	device := client.WithToken(issueToken(t, client, &user))

	device.PostJSON("/api/email/verification-notification", nil).AssertOK()

	device.PostJSON(verificationPath(t, emails), nil).AssertOK().AssertJSONPath("id", user.ID)

	verified, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if verified.EmailVerifiedAt == nil {
		t.Error("expected the email to be verified")
	}
}

func TestVerificationLinksOnlyWorkForTheirOwnUser(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))

	client.WithToken(issueToken(t, client, &user)).PostJSON("/api/email/verification-notification", nil).AssertOK()

	client.WithToken(issueToken(t, client, &other)).PostJSON(verificationPath(t, emails), nil).AssertForbidden()
}

func TestExpiredVerificationLinksAreRejected(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))
	device := client.WithToken(issueToken(t, client, &user))

	device.PostJSON("/api/email/verification-notification", nil).AssertOK()
	client.Travel(61 * time.Minute)

	device.PostJSON(verificationPath(t, emails), nil).AssertForbidden()
}

func TestVerifiedUsersAreNotSentAnotherLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.WithToken(issueToken(t, client, &user)).PostJSON("/api/email/verification-notification", nil).AssertOK()

	emails.AssertNotSent[auth.VerificationEmail]()
}

// verificationPath turns the client-app link in the queued verification email
// into the API path the client calls.
func verificationPath(t *testing.T, emails *mailtest.Fake) string {
	t.Helper()

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}

	path, ok := strings.CutPrefix(sent[0].Mailable.URL, "http://frontend.test/")
	if !ok {
		t.Fatalf("verification link %q should open the client app", sent[0].Mailable.URL)
	}

	return "/api/" + path
}
