package access

import (
	"context"
	"crypto/rand"
	"fmt"
	mathrand "math/rand/v2"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/repository"
	"app/models"
	"app/modules/community"
	"app/modules/integrations/firebase"
)

// SignInWithGoogle returns our account for a verified Google sign-in, making a learner account the first time.
func SignInWithGoogle(ctx context.Context, person firebase.Person) (models.User, error) {
	var user models.User
	err := db.Transaction(ctx, func(ctx context.Context) error {
		known, err := db.Select[struct{ UserID int64 }](ctx,
			"SELECT user_id FROM community.identities WHERE subject = ?", person.Subject)
		if err != nil {
			return err
		}
		if len(known) > 0 {
			user, err = model.Query[models.User]().WhereEq("id", known[0].UserID).First(ctx)
			return err
		}

		exists, err := model.Query[models.User]().WhereEq("email", person.Email).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			user, err = adopt(ctx, person.Email)
		} else {
			user, err = welcome(ctx, person)
		}
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, "INSERT INTO community.identities (subject, user_id) VALUES (?, ?)", person.Subject, user.ID)
		return err
	})
	return user, err
}

// adopt hands an existing account to the owner of its e-mail address. Whoever set its password never proved that the
// address was theirs, so the password and the keys stop working.
func adopt(ctx context.Context, email string) (models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		return user, err
	}
	// Staff sign in to the admin pages with their password; a Google account must not open those.
	if user.IsStaff() {
		return user, community.Invalid{Field: "id_token", Message: "This e-mail belongs to a staff account. Sign in on the admin page."}
	}
	if _, err := db.Exec(ctx, "UPDATE identity.users SET password = ?, remember_token = NULL WHERE id = ?",
		"!"+rand.Text(), user.ID); err != nil {
		return user, err
	}
	return user, repository.Queries(ctx).EraseAccountKeys(ctx, user.ID)
}

func welcome(ctx context.Context, person firebase.Person) (models.User, error) {
	name := []rune(strings.TrimSpace(person.Name))
	if len(name) == 0 {
		name = []rune("Member")
	}
	handle, err := freeHandle(ctx, string(name))
	if err != nil {
		return models.User{}, err
	}
	// Nobody knows this password: the account is opened with Google.
	return Create(ctx, Registration{
		Name: string(name[:min(len(name), 80)]), Handle: handle, Email: person.Email, Password: rand.Text() + rand.Text(),
	})
}

// freeHandle makes the public user name from the person's name, never from their e-mail address.
func freeHandle(ctx context.Context, name string) (string, error) {
	base := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, strings.ToLower(name))
	base = base[:min(len(base), 20)]
	if len(base) < 3 {
		base = "member"
	}

	q := repository.Queries(ctx)
	handle := base
	for range 20 {
		taken, err := q.HandleTaken(ctx, handle)
		if err != nil || !taken {
			return handle, err
		}
		handle = fmt.Sprintf("%s%04d", base, mathrand.IntN(10_000))
	}
	return "", fmt.Errorf("no free handle for %q", base)
}
