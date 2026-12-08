package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

type listedDevice struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Current bool   `json:"current"`
}

func TestGuestsCannotManageDevices(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/user/devices").AssertUnauthorized()
	client.DeleteJSON("/api/user/devices/1", nil).AssertUnauthorized()
}

func TestUsersCanListTheirActiveDevices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	laptop, err := actions.IssueToken(client.Context(), &user, "MacBook")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := actions.IssueToken(client.Context(), &user, "iPhone"); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.IssueToken(client.Context(), &other, "Other Device"); err != nil {
		t.Fatal(err)
	}

	res := client.WithToken(laptop).GetJSON("/api/user/devices").
		AssertOK().
		AssertJSONMissingPath("0.token").
		AssertJSONMissingPath("1.token")

	devices := res.JSON[[]listedDevice]()
	if len(devices) != 2 {
		t.Fatalf("got %d devices, want 2", len(devices))
	}

	var currentNames, otherNames []string
	for _, d := range devices {
		if d.Current {
			currentNames = append(currentNames, d.Name)
		} else {
			otherNames = append(otherNames, d.Name)
		}
	}
	if len(currentNames) != 1 || currentNames[0] != "MacBook" {
		t.Errorf("current devices = %v, want [MacBook]", currentNames)
	}
	if len(otherNames) != 1 || otherNames[0] != "iPhone" {
		t.Errorf("other devices = %v, want [iPhone]", otherNames)
	}
}

func TestUsersCanRevokeASpecificDevice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	current, err := actions.IssueToken(client.Context(), &user, "MacBook")
	if err != nil {
		t.Fatal(err)
	}
	revoked, err := actions.IssueToken(client.Context(), &user, "Old Phone")
	if err != nil {
		t.Fatal(err)
	}

	devices := client.WithToken(current).GetJSON("/api/user/devices").AssertOK().JSON[[]listedDevice]()
	var targetID int64
	for _, d := range devices {
		if d.Name == "Old Phone" {
			targetID = d.ID
		}
	}
	if targetID == 0 {
		t.Fatal("expected Old Phone in listed devices")
	}

	client.WithToken(current).DeleteJSON(fmt.Sprintf("/api/user/devices/%d", targetID), nil).AssertNoContent()

	client.WithToken(current).GetJSON("/api/user").AssertOK()
	client.WithToken(revoked).GetJSON("/api/user").AssertUnauthorized()
}

func TestUsersCannotRevokeAnotherUsersDevice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	otherToken := issueToken(t, client, &other)

	stored, err := model.Query[models.AccessToken]().WhereEq("user_id", other.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).DeleteJSON(fmt.Sprintf("/api/user/devices/%d", stored.ID), nil).AssertNotFound()
	client.WithToken(otherToken).GetJSON("/api/user").AssertOK()
}
