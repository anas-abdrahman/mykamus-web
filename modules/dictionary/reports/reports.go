// Package reports keeps what visitors say is wrong with an entry, until staff deal with it.
package reports

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// reportRow is a visitor's report as it is stored.
type reportRow struct {
	ID        int64
	EntryID   int64
	Message   string
	CreatedAt time.Time
}

func openReports() *db.Query {
	return db.Table(tables.Reports).Select("id", "entry_id", "message", "created_at").WhereNull("resolved_at")
}

// CreateReport keeps what a visitor says is wrong with an entry.
func CreateReport(ctx context.Context, entryID int64, message string) error {
	return db.Table(tables.Reports).Insert(ctx, db.Values{"entry_id": entryID, "message": message})
}

// CountOpenReports is how many reports nobody has dealt with yet.
func CountOpenReports(ctx context.Context) (int, error) {
	return openReports().Count(ctx)
}

// CountOpenEntryReports is how many reports on one entry nobody has dealt with yet.
func CountOpenEntryReports(ctx context.Context, entryID int64) (int, error) {
	return openReports().WhereEq("entry_id", entryID).Count(ctx)
}

// OpenReports are the reports nobody has dealt with yet, the latest first.
func OpenReports(ctx context.Context, most int) ([]models.Report, error) {
	return toReports(openReports().OrderByDesc("id").Limit(most).Get[reportRow](ctx))
}

// OpenEntryReports are the reports on one entry that nobody has dealt with yet, the latest first.
func OpenEntryReports(ctx context.Context, entryID int64) ([]models.Report, error) {
	return toReports(openReports().WhereEq("entry_id", entryID).OrderByDesc("id").Get[reportRow](ctx))
}

// ResolveReport takes a report off the list. It reports false when there was no open report with the id.
func ResolveReport(ctx context.Context, id int64, resolver models.User) (bool, error) {
	changed, err := openReports().WhereEq("id", id).Update(ctx, db.Values{
		"resolved_at": time.Now(), "resolved_by": resolver.ID,
	})
	return changed > 0, err
}

func toReports(rows []reportRow, err error) ([]models.Report, error) {
	if err != nil {
		return nil, err
	}
	result := make([]models.Report, len(rows))
	for index, row := range rows {
		result[index] = models.Report{ID: row.ID, EntryID: row.EntryID, Message: row.Message, CreatedAt: row.CreatedAt}
	}
	return result, nil
}
