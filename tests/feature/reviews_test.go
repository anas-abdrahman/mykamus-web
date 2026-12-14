package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/modules/dictionary"
	"app/modules/dictionary/relations"
)

// reviewers are accounts that try to review: an admin, and users with and without a group that lets them vouch.
func reviewers(w *town) map[string]person {
	admin := w.member("ketua")
	if _, err := db.Exec(w.ctx, "UPDATE identity.users SET role = 'admin' WHERE id = ?", admin.id); err != nil {
		w.t.Fatal(err)
	}
	return map[string]person{
		"admin":                admin,
		"editor":               w.member("penyunting").with("editor"),
		"expert in lexicon":    w.member("pakar_kata").with("expert", "lexicon"),
		"expert in morphology": w.member("pakar_saraf").with("expert", "morphology"),
		"moderator":            w.member("penyederhana").with("moderator"),
		"user":                 w.member("biasa"),
		// A grant of the admin group does not make a user an admin.
		"user with admin group": w.member("nama_saja").with("admin"),
	}
}

func TestOnlyAnAdminDecidesWhatRelationsAreShown(t *testing.T) {
	w := openTown(t)
	people := reviewers(w)
	staff := w.client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	if err := relations.Add(w.ctx, staff, 1, 2, "synonym"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(w.ctx,
		"INSERT INTO semantics.relations (from_entry_id, to_entry_id, type_code, origin) VALUES (1, 3, 'antonym', 'ai')"); err != nil {
		t.Fatal(err)
	}
	synonym := w.number("select id from semantics.relations where from_entry_id = 1 and to_entry_id = 2")
	antonym := w.number("select id from semantics.relations where from_entry_id = 1 and to_entry_id = 3")

	record := func(id int64) string {
		var found string
		err := db.From(w.ctx).QueryRowContext(w.ctx, `select review_status || ' ' || coalesce(verified_by, 0) || ' ' ||
coalesce(source_id, 0) from semantics.relations where id = $1`, id).Scan(&found)
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	shown := func() int {
		response := w.client.Get("/api/v1/words/1/related")
		want(t, 200, response.Status, response.Body)
		return len(list(decode(t, response.Body)["results"]))
	}
	review := func(who string, id int64, status string, code int) {
		t.Helper()
		answer := people[who].PutJSON(community+fmt.Sprintf("/reviews/relation/%d", id), map[string]any{
			"status": status, "source": map[string]any{"kind": "book", "title": "Lisan al-Arab"},
		})
		if answer.Status != code {
			t.Errorf("%s marking relation %d %s: status %d, want %d: %.200s", who, id, status, answer.Status, code, answer.Body)
		}
	}
	// refused checks that nothing was written: not the relation, not what is shown, not a source.
	refused := func(who string, id int64, status string) {
		t.Helper()
		audited := "select count(*) from moderation.audit_log"
		before, public, sources, audit := record(id), shown(), w.number("select count(*) from sources.sources"), w.number(audited)
		review(who, id, status, 403)
		if record(id) != before || shown() != public || w.number("select count(*) from sources.sources") != sources ||
			w.number(audited) != audit {
			t.Errorf("%s marking relation %d %s was refused but changed something", who, id, status)
		}
	}
	others := []string{"editor", "expert in lexicon", "expert in morphology", "moderator", "user", "user with admin group"}

	// One relation an admin made is shown; one a machine suggested is not.
	for _, who := range others {
		refused(who, synonym, "rejected")
		refused(who, synonym, "verified")
		refused(who, antonym, "verified")
	}
	if shown() != 1 {
		t.Fatalf("%d relations shown", shown())
	}

	// Not even turning down what nobody has decided: that is the admin's too.
	for _, who := range others {
		refused(who, antonym, "rejected")
	}

	// An admin's review is recorded.
	recorded := w.number("select count(*) from moderation.audit_log where action = 'data.verified' and subject_id = $1", antonym)
	review("admin", antonym, "verified", 204)
	if w.number("select count(*) from moderation.audit_log where action = 'data.verified' and subject_id = $1", antonym) != recorded+1 {
		t.Error("the admin's review was not recorded")
	}
	if shown() != 2 {
		t.Errorf("the admin verified: %d shown", shown())
	}
	review("admin", synonym, "rejected", 204)
	review("admin", antonym, "rejected", 204)
	if shown() != 0 {
		t.Errorf("the admin rejected: %d shown", shown())
	}
	refused("editor", synonym, "verified")

	// A missing relation: refused before it is looked for, so a non-admin learns nothing; an admin gets 404.
	review("editor", 999999, "rejected", 403)
	review("admin", 999999, "rejected", 404)
}

// Examples are shown whatever their review says, so reviewing one publishes and hides nothing.
func TestReviewingAnExampleDoesNotChangeWhatIsShown(t *testing.T) {
	w := openTown(t)
	people := reviewers(w)
	example := w.number("insert into corpus.examples (entry_id, position) values (1, 0) returning id")
	if _, err := db.Exec(w.ctx,
		"insert into corpus.example_texts (example_id, language_code, text) values (?, 'ms', 'Ayat contoh ujian.')", example); err != nil {
		t.Fatal(err)
	}
	// The word page shows examples. It is served from memory, so also read what a reload would take from the database.
	slug := decode(t, w.client.Get("/api/v1/words/1").Body)["slug"].(string)
	page := w.client.Get("/word/" + slug)
	want(t, 200, page.Status, page.Body)
	contains(t, fmt.Sprint(props(t, page.Body, "Word")["detail"]), "Ayat contoh ujian.")
	stored := func() string {
		t.Helper()
		one, err := dictionary.Read(w.ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		all, err := dictionary.ReadAll(w.ctx)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(one.Examples, all[0].Examples)
	}
	before := stored()
	contains(t, before, "Ayat contoh ujian.")
	path := fmt.Sprintf("/reviews/example/%d", example)

	for who, code := range map[string]int{
		"editor": 204, "expert in lexicon": 204, "admin": 204, "expert in morphology": 403, "user": 403,
	} {
		for _, status := range []string{"rejected", "verified"} {
			people[who].put(path, map[string]any{"status": status}, code)
			if got := stored(); got != before {
				t.Errorf("%s marking the example %s changed the public word: %s", who, status, got)
			}
		}
	}
}
