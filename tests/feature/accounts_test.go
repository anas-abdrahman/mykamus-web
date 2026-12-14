package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/modules/community/access"
)

// grant gives an account a group of permissions, as roles saved earlier are held.
func grant(t *testing.T, client *laraveltest.Client, userID int64, group string) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "INSERT INTO access.user_roles (user_id, role_code) VALUES (?, ?)", userID, group); err != nil {
		t.Fatal(err)
	}
}

func newAccount(client *laraveltest.Client, role models.Role) models.User {
	return client.Create(factories.User, func(u *models.User) { u.Role = role })
}

func permissionsOf(t *testing.T, client *laraveltest.Client, userID int64) []string {
	t.Helper()
	viewer, err := access.ViewerOf(client.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(viewer.Permissions)
	return viewer.Permissions
}

var adminPages = []string{"/admin", "/admin/new", "/admin/entries/1", "/admin/export", "/admin/check", "/admin/reports",
	"/admin/bab", "/admin/tasrif"}

func TestOnlyAdminsReachTheAdminPages(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	for _, path := range adminPages {
		response := client.NewBrowser().ActingAs(&admin).WithoutRedirects().Get(path)
		if response.Status != 200 {
			t.Errorf("an admin got %d from %s", response.Status, path)
		}
	}

	// A user, and users holding each group of permissions.
	others := map[string]models.User{"user": newAccount(client, models.Learner)}
	for _, group := range access.Grantable {
		holder := newAccount(client, models.Learner)
		grant(t, client, holder.ID, group)
		others["holds "+group] = holder
	}
	for who, user := range others {
		browser := client.NewBrowser().ActingAs(&user).WithoutRedirects()
		for _, path := range adminPages {
			if response := browser.Get(path); response.Status != 403 {
				t.Errorf("%s got %d from %s", who, response.Status, path)
			}
		}
	}

	// Refused, they may still sign out there, to sign in again as an admin.
	learner := others["user"]
	post(t, client.NewBrowser().ActingAs(&learner).WithoutRedirects(), "/admin/logout", nil, 302)
}

func TestOnlyAdminsSignInToTheAdminPages(t *testing.T) {
	client := open(t)
	user := newAccount(client, models.Learner)
	visitor := client.NewBrowser()

	refused := visitor.From("/admin/login").Post("/admin/login", url.Values{"email": {user.Email}, "password": {"password"}})
	contains(t, refused.Body, "Wrong e-mail address or password.")
	visitor.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

// A grant of the admin group, which no code writes, gives a user nothing: being an admin is the kind of account.
func TestAnAdminGrantGivesNothing(t *testing.T) {
	client := open(t)
	plain := permissionsOf(t, client, newAccount(client, models.Learner).ID)
	granted := newAccount(client, models.Learner)
	grant(t, client, granted.ID, "admin")
	if got := permissionsOf(t, client, granted.ID); !slices.Equal(got, plain) {
		t.Errorf("permissions %v, a user has %v", got, plain)
	}
	if slices.Contains(access.Grantable, "admin") {
		t.Error("admin can be given")
	}
	admin := newAccount(client, models.Admin)
	if got := permissionsOf(t, client, admin.ID); !slices.Contains(got, "content.moderate") {
		t.Errorf("an admin has %v", got)
	}
}

// The last admin cannot delete their account: the dictionary would be left with nobody to publish.
func TestTheLastAdminStays(t *testing.T) {
	client := open(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	if err := access.Delete(client.Context(), user.ID); err == nil {
		t.Fatal("the last admin was deleted")
	}
}
