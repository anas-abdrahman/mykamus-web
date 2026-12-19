package community

import (
	"encoding/json"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/modules/learning/progress"
)

// Progress is one word's record as the browser keeps it, under a key such as "12:meaning".
type Progress struct {
	Box     int   `json:"box"`
	Due     int   `json:"due"`
	Recalls int   `json:"recalls"`
	Counted int   `json:"counted"`
	At      int64 `json:"at,omitempty"`
}

// StudyForm is the browser's records, sent as the JSON it keeps them in.
type StudyForm struct {
	Records string `json:"records"`
}

// Rules says what the form must hold: a few megabytes at most, enough for every word of the limit.
func (f *StudyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Records, rule.Required.Message("Nothing to sync."), rule.Max(4_000_000).Message("Too much to sync at once.")),
	)
}

// Study is where a signed-in learner chooses to keep their practice in their account, to carry it to another browser.
func Study(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, "/community/study")
	}
	kept, err := progress.StudyRecordsOf(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("community/Study", inertia.Props{"records": asBrowserRecords(kept)})
}

// SyncStudy keeps the records the browser sends, the newer of each pair winning, and shows what is kept now.
func SyncStudy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, "/community/study")
	}
	form, err := r.Validate[StudyForm]()
	if err != nil {
		return web.Fail(err)
	}
	var sent map[string]Progress
	if err := json.Unmarshal([]byte(form.Records), &sent); err != nil {
		return web.Abort(http.StatusUnprocessableEntity)
	}
	if len(sent) > progress.MostStudyWords {
		return web.Abort(http.StatusRequestEntityTooLarge)
	}
	records := make([]progress.StudyRecord, 0, len(sent))
	for key, one := range sent {
		entryID, skill, ok := progress.ParseStudyKey(key)
		if !ok {
			continue
		}
		records = append(records, progress.StudyRecord{EntryID: entryID, Skill: skill, Box: one.Box, Due: one.Due,
			Recalls: one.Recalls, Counted: one.Counted, AnsweredAt: one.At})
	}
	if _, err := progress.SyncStudy(r, user.ID, records); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/community/study")
}

// asBrowserRecords writes kept records the way the browser keeps them.
func asBrowserRecords(kept []progress.StudyRecord) map[string]Progress {
	records := make(map[string]Progress, len(kept))
	for _, one := range kept {
		records[progress.StudyKey(one.EntryID, one.Skill)] = Progress{
			Box: one.Box, Due: one.Due, Recalls: one.Recalls, Counted: one.Counted, At: one.AnsweredAt,
		}
	}
	return records
}
