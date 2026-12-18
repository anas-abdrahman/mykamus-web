package access

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/modules/community"
)

// CheckPassword confirms that the person asking is the owner of the account.
func CheckPassword(ctx context.Context, userID int64, password string) (bool, error) {
	user, err := model.Query[models.User]().WhereEq("id", userID).First(ctx)
	if err != nil {
		return false, err
	}
	return hash.Check(password, user.Password), nil
}

// Delete erases who an account was, and what was only its owner's: word lists, study records, blocks, the Google
// identity and sessions. What others rely on stays, under "Deleted account": decided suggestions, votes, reports and
// the audit log. The last admin cannot be deleted.
func Delete(ctx context.Context, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		account, err := model.Query[models.User]().WhereEq("id", userID).WhereNull("anonymised_at").LockForUpdate().
			First(ctx)
		if err != nil {
			return err
		}
		if account.Role == models.Admin {
			others, err := model.Query[models.User]().WhereEq("role", string(models.Admin)).WhereNe("id", userID).
				WhereNull("anonymised_at").Exists(ctx)
			if err != nil {
				return err
			}
			if !others {
				return community.Invalid{Field: "account", Message: "The last admin cannot be deleted."}
			}
		}

		for _, owned := range []*db.Query{
			db.Table("learning.decks").WhereEq("owner_id", userID),
			db.Table("progress.study_records").WhereEq("user_id", userID),
			db.Table("community.terms_acceptances").WhereEq("user_id", userID),
			db.Table("community.identities").WhereEq("user_id", userID),
			db.Table("community.blocks").WhereGroup(func(query *db.Query) *db.Query {
				return query.WhereEq("blocker_id", userID).OrWhereEq("blocked_id", userID)
			}),
			// Sessions hold the address and browser of whoever was signed in.
			db.Table("sessions").WhereEq("user_id", userID),
		} {
			if _, err := owned.Delete(ctx); err != nil {
				return err
			}
		}

		// What a member wrote with a suggestion or a report goes; a suggestion nobody has decided yet is withdrawn.
		suggestions := db.Table("community.corrections").WhereEq("author_id", userID)
		if _, err := suggestions.Update(ctx, db.Values{"note": ""}); err != nil {
			return err
		}
		if _, err := suggestions.WhereEq("status", "pending").Update(ctx, db.Values{"status": "rejected"}); err != nil {
			return err
		}
		if _, err := db.Table("community.correction_reports").WhereEq("reporter_id", userID).Update(ctx, db.Values{"details": ""}); err != nil {
			return err
		}

		// The handle is replaced, not freed: whoever took it next would inherit what mentions it.
		now := time.Now()
		_, err = db.Table("community.profiles").WhereEq("user_id", userID).Update(ctx, db.Values{
			"handle": "deleted_" + strconv.FormatInt(userID, 10), "display_name": "Deleted account", "bio": "",
			"updated_at": now,
		})
		if err != nil {
			return err
		}
		_, err = model.Query[models.User]().WhereEq("id", userID).Update(ctx, db.Values{
			"name": "Deleted account", "email": "deleted-" + strconv.FormatInt(userID, 10) + "@invalid",
			"email_verified_at": nil, "password": "!", "remember_token": nil, "role": string(models.Learner),
			"anonymised_at": now, "updated_at": now,
		})
		if err != nil {
			return err
		}
		return community.Audit(ctx, userID, "account.delete", "user", userID, nil)
	})
}
