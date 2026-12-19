package access

import (
	"context"
	"crypto/rand"
	"fmt"
	mathrand "math/rand/v2"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/tables"
	"app/models"
	"app/modules/community"
	"app/modules/integrations/firebase"
)

const (
	// longestName is the most letters of a person's name that an account keeps.
	longestName = 80
	// defaultName is what an account is called when Google gives no name.
	defaultName = "Member"
	// A handle is made of at most longestHandleBase letters and digits of the name, and of defaultHandleBase when the
	// name has fewer than shortestHandleBase of them; a taken one gets four digits more, up to handleAttempts times.
	longestHandleBase  = 20
	shortestHandleBase = 3
	defaultHandleBase  = "member"
	handleAttempts     = 20
	// handleSuffixLimit is where the number added to a taken handle ends, as it is written with handleSuffixDigits digits.
	handleSuffixLimit  = 10_000
	handleSuffixDigits = 4
)

// SignInWithGoogle returns our account for a verified Google sign-in, making a learner account the first time.
func SignInWithGoogle(ctx context.Context, person firebase.Person) (models.User, error) {
	var user models.User
	err := db.Transaction(ctx, func(ctx context.Context) error {
		knownID, err := identities().WhereEq("subject", person.Subject).Pluck[int64](ctx, "user_id")
		if err != nil {
			return err
		}
		if len(knownID) > 0 {
			user, err = model.Query[models.User]().WhereEq("id", knownID[0]).First(ctx)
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
		return identities().Insert(ctx, db.Values{"subject": person.Subject, "user_id": user.ID})
	})
	return user, err
}

func identities() *db.Query { return db.Table(tables.Identities) }

// adopt hands an existing account to the owner of its e-mail address. Whoever set its password never proved that the
// address was theirs, so the password stops working.
func adopt(ctx context.Context, email string) (models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err != nil {
		return user, err
	}
	// Staff sign in to the admin pages with their password; a Google account must not open those.
	if user.IsStaff() {
		return user, community.Invalid{Field: "id_token", Message: "This e-mail belongs to a staff account. Sign in on the admin page."}
	}
	_, err = db.Table(tables.Users).WhereEq("id", user.ID).Update(ctx, db.Values{
		"password": unusablePassword + rand.Text(), "remember_token": nil,
	})
	return user, err
}

func welcome(ctx context.Context, person firebase.Person) (models.User, error) {
	name := []rune(strings.TrimSpace(person.Name))
	if len(name) == 0 {
		name = []rune(defaultName)
	}
	handle, err := freeHandle(ctx, string(name))
	if err != nil {
		return models.User{}, err
	}
	// Nobody knows this password: the account is opened with Google.
	return Create(ctx, Registration{
		Name: string(name[:min(len(name), longestName)]), Handle: handle, Email: person.Email, Password: rand.Text() + rand.Text(),
	})
}

// freeHandle makes the public user name from the person's name, never from their e-mail address.
func freeHandle(ctx context.Context, name string) (string, error) {
	base := strings.Map(func(character rune) rune {
		if character >= 'a' && character <= 'z' || character >= '0' && character <= '9' {
			return character
		}
		return -1
	}, strings.ToLower(name))
	base = base[:min(len(base), longestHandleBase)]
	if len(base) < shortestHandleBase {
		base = defaultHandleBase
	}

	handle := base
	for range handleAttempts {
		taken, err := handleTaken(ctx, handle)
		if err != nil || !taken {
			return handle, err
		}
		handle = fmt.Sprintf("%s%0*d", base, handleSuffixDigits, mathrand.IntN(handleSuffixLimit))
	}
	return "", fmt.Errorf("no free handle for %q", base)
}
