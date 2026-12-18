package access

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/tables"
	"app/models"
	"app/modules/community"
)

const (
	// What an erased account is called, in place of who it was.
	deletedName         = "Deleted account"
	deletedHandlePrefix = "deleted_"
	deletedEmailPrefix  = "deleted-"
	deletedEmailDomain  = "@invalid"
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
			db.Table(tables.Decks).WhereEq("owner_id", userID),
			db.Table(tables.StudyRecords).WhereEq("user_id", userID),
			db.Table(tables.TermsAcceptances).WhereEq("user_id", userID),
			db.Table(tables.Identities).WhereEq("user_id", userID),
			db.Table(tables.Blocks).WhereGroup(func(query *db.Query) *db.Query {
				return query.WhereEq("blocker_id", userID).OrWhereEq("blocked_id", userID)
			}),
			// Sessions hold the address and browser of whoever was signed in.
			db.Table(tables.Sessions).WhereEq("user_id", userID),
		} {
			if _, err := owned.Delete(ctx); err != nil {
				return err
			}
		}

		// What a member wrote with a suggestion or a report goes; a suggestion nobody has decided yet is withdrawn.
		suggestions := db.Table(tables.Corrections).WhereEq("author_id", userID)
		if _, err := suggestions.Update(ctx, db.Values{"note": ""}); err != nil {
			return err
		}
		if _, err := suggestions.WhereEq("status", models.CorrectionPending).
			Update(ctx, db.Values{"status": models.CorrectionRejected}); err != nil {
			return err
		}
		if _, err := db.Table(tables.CorrectionReports).WhereEq("reporter_id", userID).Update(ctx, db.Values{"details": ""}); err != nil {
			return err
		}

		// The handle is replaced, not freed: whoever took it next would inherit what mentions it.
		now := time.Now()
		_, err = db.Table(tables.Profiles).WhereEq("user_id", userID).Update(ctx, db.Values{
			"handle": deletedHandlePrefix + strconv.FormatInt(userID, 10), "display_name": deletedName, "bio": "",
			"updated_at": now,
		})
		if err != nil {
			return err
		}
		_, err = model.Query[models.User]().WhereEq("id", userID).Update(ctx, db.Values{
			"name": deletedName, "email": deletedEmailPrefix + strconv.FormatInt(userID, 10) + deletedEmailDomain,
			"email_verified_at": nil, "password": unusablePassword, "remember_token": nil, "role": string(models.Learner),
			"anonymised_at": now, "updated_at": now,
		})
		if err != nil {
			return err
		}
		return community.Audit(ctx, userID, community.ActionAccountDelete, community.SubjectUser, userID, nil)
	})
}
