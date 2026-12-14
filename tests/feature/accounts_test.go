package feature_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	sqlfiles "app/database/sql"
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

	// A user, an account still marked with the retired kind, and users holding each group of permissions.
	others := map[string]models.User{"user": newAccount(client, models.Learner), "old teacher": newAccount(client, "teacher")}
	for _, group := range append(slices.Clone(access.Grantable), "teacher") {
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
	contains(t, refused.Body, "E-mel atau kata laluan salah.")
	visitor.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
}

// "teacher" is no longer a kind of account: it counts as a user, and a grant of it gives nothing.
func TestTheRetiredTeacherKindIsAUser(t *testing.T) {
	client := open(t)
	user := newAccount(client, models.Learner)
	old := newAccount(client, "teacher")
	grant(t, client, old.ID, "teacher")
	granted := newAccount(client, models.Learner)
	grant(t, client, granted.ID, "teacher")

	plain := permissionsOf(t, client, user.ID)
	for _, id := range []int64{old.ID, granted.ID} {
		if got := permissionsOf(t, client, id); !slices.Equal(got, plain) {
			t.Errorf("permissions %v, a user has %v", got, plain)
		}
	}
	if slices.Contains(access.Grantable, "teacher") {
		t.Error("teacher can still be given")
	}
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
	if got := permissionsOf(t, client, admin.ID); !slices.Contains(got, "roles.manage") {
		t.Errorf("an admin has %v", got)
	}
}

// Migration 024 renames what is left, keeps the accounts and their ids, and records it.
func TestMigrationMakesTeachersUsers(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	old := newAccount(client, "teacher")
	grant(t, client, old.ID, "teacher")

	script, err := sqlfiles.Schema.ReadFile("schema/024_two_account_kinds.sql")
	if err != nil {
		t.Fatal(err)
	}
	for statement := range strings.SplitSeq(string(script), ";\n") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := db.Exec(client.Context(), statement); err != nil {
			t.Fatal(err)
		}
	}

	roles, err := db.Select[struct {
		ID   int64
		Role string
	}](client.Context(), "SELECT id, role FROM identity.users ORDER BY id")
	if err != nil || len(roles) != 2 {
		t.Fatalf("accounts %v (%v)", roles, err)
	}
	if roles[0].ID != admin.ID || roles[0].Role != "admin" || roles[1].ID != old.ID || roles[1].Role != "learner" {
		t.Errorf("accounts %+v", roles)
	}
	recorded, err := db.Select[struct{ Total int }](client.Context(),
		"SELECT count(*) AS total FROM moderation.audit_log WHERE action = 'account.role_changed' AND subject_id = ?", old.ID)
	if err != nil || recorded[0].Total != 1 {
		t.Errorf("the change is not recorded: %v (%v)", recorded, err)
	}
	kept, err := db.Select[struct{ Total int }](client.Context(),
		"SELECT count(*) AS total FROM access.user_roles WHERE user_id = ?", old.ID)
	if err != nil || kept[0].Total != 1 {
		t.Errorf("the old grant was removed: %v (%v)", kept, err)
	}
}

// The last admin cannot delete their account: the dictionary would be left with nobody to publish.
func TestTheLastAdminStays(t *testing.T) {
	client := open(t)
	user := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	if err := access.Delete(client.Context(), user.ID, false); err == nil {
		t.Fatal("the last admin was deleted")
	}
}
