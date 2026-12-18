package migrations

import (
	"fmt"
	"strings"

	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

// quoted writes a value as an SQL string. The values come from enums, never from users, but doubling the quotes keeps
// the helper safe whatever a later enum holds.
func quoted[Value ~string](value Value) string {
	return "'" + strings.ReplaceAll(string(value), "'", "''") + "'"
}

// oneOf is the condition for a column that holds one of the values of an enum, so the database allows exactly what the
// code names.
func oneOf[Value ~string](column string, values ...Value) string {
	quotedValues := make([]string, len(values))
	for index, value := range values {
		quotedValues[index] = quoted(value)
	}

	return column + " IN (" + strings.Join(quotedValues, ", ") + ")"
}

// equalTo is the condition for a column that holds one value of an enum.
func equalTo[Value ~string](column string, value Value) string {
	return column + " = " + quoted(value)
}

// isJSONObject is the condition for a JSONB column that holds an object, not an array or a bare value.
func isJSONObject(column string) string {
	return "jsonb_typeof(" + column + ") = 'object'"
}

// isNotEmpty is the condition for a text column that holds something.
func isNotEmpty(column string) string {
	return column + " <> ''"
}

// checkedKnowledge adds what every piece of knowledge a person checks carries: where it came from, whether it is
// checked, and who checked it when. The checks keep the three in step: a row is unverified exactly when nobody checked
// it, and the time is set exactly when somebody did. Each check is named after the table, such as relations_origin_check.
func checkedKnowledge(table *schema.Blueprint, name string) {
	table.Text("origin").Default(string(models.OriginPerson))
	table.Text("review_status").Default(string(models.ReviewUnverified))
	table.ForeignID("verified_by").Nullable().References(tables.Users)
	table.Timestamp("verified_at").Nullable()

	table.Check(name+"_origin_check", oneOf("origin", models.Sources()...))
	table.Check(name+"_review_status_check", oneOf("review_status", models.ReviewStatuses()...))
	table.Check(name+"_verified_by_check",
		fmt.Sprintf("(%s) = (verified_by IS NULL)", equalTo("review_status", models.ReviewUnverified)))
	table.Check(name+"_verified_at_check", "(verified_by IS NULL) = (verified_at IS NULL)")
}
