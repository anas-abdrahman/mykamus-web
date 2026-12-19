package feature_test

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/modules/community/access"
)

// setRole makes an account another kind of account.
func setRole(t *testing.T, client *laraveltest.Client, userID int64, role models.Role) {
	t.Helper()
	if _, err := model.Query[models.User]().WhereEq("id", userID).Update(client.Context(), db.Values{"role": string(role)}); err != nil {
		t.Fatal(err)
	}
}

func newAccount(client *laraveltest.Client, role models.Role) models.User {
	return client.Create(factories.User, func(u *models.User) { u.Role = role })
}

func permissionsOf(t *testing.T, client *laraveltest.Client, userID int64) []models.Permission {
	t.Helper()
	viewer, err := access.ViewerOf(client.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(viewer.Permissions)
	return viewer.Permissions
}

var adminPages = []string{"/admin", "/admin/new", "/admin/entries/1", "/admin/export", "/admin/check", "/admin/reports",
	"/admin/bab", "/admin/tasrif", "/admin/grammar"}

func TestOnlyAdminsReachTheAdminPages(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	for _, path := range adminPages {
		response := client.NewBrowser().ActingAs(&admin).WithoutRedirects().Get(path)
		if response.Status != 200 {
			t.Errorf("an admin got %d from %s", response.Status, path)
		}
	}

	others := map[string]models.User{
		"a learner":   newAccount(client, models.Learner),
		"a moderator": newAccount(client, models.Moderator),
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
	learner := others["a learner"]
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

// Each kind of account may do what access.role_permissions gives it, and nothing more.
func TestEachRoleHasItsPermissions(t *testing.T) {
	client := open(t)
	for role, permissions := range map[models.Role][]models.Permission{
		models.Learner:   {models.PermissionCreateContent},
		models.Moderator: {models.PermissionCreateContent, models.PermissionModerate},
		models.Admin:     {models.PermissionCreateContent, models.PermissionModerate},
	} {
		if got := permissionsOf(t, client, newAccount(client, role).ID); !slices.Equal(got, permissions) {
			t.Errorf("%s has %v, want %v", role, got, permissions)
		}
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

// An admin is made with a long enough password and an e-mail address no other account has, kept in lower case.
func TestCreateAdmin(t *testing.T) {
	client := open(t)
	ctx := client.Context()
	password := strings.Repeat("a", access.LeastAdminPasswordLength)

	if _, err := access.CreateAdmin(ctx, "Admin", "admin@example.com", password[1:]); !errors.Is(err, access.ErrPasswordTooShort) {
		t.Fatalf("short password: got %v, want ErrPasswordTooShort", err)
	}
	admin, err := access.CreateAdmin(ctx, " Admin ", " Admin@Example.com ", password)
	if err != nil {
		t.Fatal(err)
	}
	if admin.Name != "Admin" || admin.Email != "admin@example.com" || admin.Role != models.Admin {
		t.Errorf("got %q %q %q, want the trimmed name, the lower-case address and the admin role", admin.Name, admin.Email, admin.Role)
	}
	if !hash.Check(password, admin.Password) {
		t.Error("the password does not match its hash")
	}
	if _, err := access.CreateAdmin(ctx, "Other", "ADMIN@example.com", password); !errors.Is(err, access.ErrEmailTaken) {
		t.Fatalf("taken address: got %v, want ErrEmailTaken", err)
	}
}
