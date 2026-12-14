package access

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/queries"
	"app/database/repository"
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

// Delete erases who an account was, and what was only its owner's: keys, sessions, profile, follows, bookmarks,
// study records, recordings, drafts and private texts. What others rely on stays, under "Deleted account": public
// questions and answers (unless everything is asked for), votes, reviews, reports and the audit log.
func Delete(ctx context.Context, userID int64, everything bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		account, err := q.LockAccount(ctx, userID)
		if err != nil {
			return repository.Found(err, "identity.users")
		}
		if account.Role == string(models.Admin) {
			others, err := q.CountOtherAdmins(ctx, userID)
			if err != nil {
				return err
			}
			if others == 0 {
				return community.Invalid{Field: "account", Message: "The last admin cannot be deleted."}
			}
		}

		// Texts before the profile and the memberships, which decide nothing here but are erased below.
		if err := q.EraseUnsharedContent(ctx, queries.EraseUnsharedContentParams{UserID: userID, Everything: everything}); err != nil {
			return err
		}
		if everything {
			if err := q.EraseProposalTexts(ctx, userID); err != nil {
				return err
			}
		}
		recordings, err := q.EraseRecordings(ctx, userID)
		if err != nil {
			return err
		}
		for _, asset := range recordings {
			if err := q.DeleteAsset(ctx, asset); err != nil {
				return err
			}
		}
		for _, erase := range []func(context.Context, int64) error{
			q.EraseEditHistory, q.HandOverGroups, q.EraseMemberships, q.EraseAccountKeys, q.EraseRoles,
			q.ClearExpertise, q.EraseFollows, q.EraseBookmarks, q.EraseNotifications, q.EraseDecks, q.EraseStudy,
			q.EraseLessonProgress, q.EraseReviewStates, q.EraseStudyDays, q.EraseActivities, q.EraseAchievements,
			q.EraseStudyPlans, q.EraseTutoring, q.EraseQuizAttempts, q.EraseWriting, q.EraseListening,
			q.EraseSpeakingAttempts, q.AnonymiseProfile, q.AnonymiseContributor, q.AnonymiseUser,
		} {
			if err := erase(ctx, userID); err != nil {
				return err
			}
		}
		// What a member wrote with a suggestion goes; a suggestion nobody has decided yet is withdrawn.
		if _, err := db.Exec(ctx, `UPDATE community.corrections SET note = '',
status = CASE status WHEN 'pending' THEN 'rejected' ELSE status END WHERE author_id = ?`, userID); err != nil {
			return err
		}
		for _, statement := range []string{
			"DELETE FROM community.blocks WHERE blocker_id = ? OR blocked_id = ?",
			"DELETE FROM community.terms_acceptances WHERE user_id = ? AND user_id = ?",
			"UPDATE community.correction_reports SET details = '' WHERE reporter_id = ? AND reporter_id = ?",
		} {
			if _, err := db.Exec(ctx, statement, userID, userID); err != nil {
				return err
			}
		}
		if _, err := db.Exec(ctx, "DELETE FROM progress.study_records WHERE user_id = ?", userID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "DELETE FROM community.identities WHERE user_id = ?", userID); err != nil {
			return err
		}
		// Sessions hold the address and browser of whoever was signed in.
		if _, err := db.Table("sessions").Where("user_id", "=", userID).Delete(ctx); err != nil {
			return err
		}
		return community.Audit(ctx, userID, "account.delete", "user", userID, map[string]any{"everything": everything})
	})
}
