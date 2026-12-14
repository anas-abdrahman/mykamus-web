package feature_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/community/access"
	"app/database/factories"
	"app/database/queries"
	"app/dictionary"
	"app/models"
	"app/repository"
	"app/tests"
)

const community = "/api/v1/community"

// town is the site with its community switched on.
type town struct {
	t      *testing.T
	client *laraveltest.Client
	ctx    context.Context
	people int
}

// person is a signed-in member (or, with no handle, a visitor).
type person struct {
	*laraveltest.Client
	town   *town
	id     int64
	handle string
	token  string
}

func openTown(t *testing.T) *town {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{"COMMUNITY_ENABLED": "true", "ANTHROPIC_API_KEY": ""}))
	if _, err := dictionary.Import(client.Context(), "../testdata/dictionary.jsonl.gz"); err != nil {
		t.Fatal(err)
	}
	return &town{t: t, client: client, ctx: client.Context()}
}

// Each person comes from an address of their own, so one does not use up another's request limit.
func (w *town) address() string {
	w.people++
	return "10.1." + strconv.Itoa(w.people/200) + "." + strconv.Itoa(w.people%200+1)
}

func (w *town) visitor() person {
	return person{Client: w.client.NewBrowser().WithIP(w.address()), town: w}
}

// member registers through the API, as anyone would.
func (w *town) member(handle string) person {
	w.t.Helper()
	visitor := w.visitor()
	answer := visitor.PostJSON(community+"/accounts", map[string]any{
		"name": strings.ToUpper(handle[:1]) + handle[1:], "handle": handle, "email": handle + "@example.test",
		"password": "rahsia-yang-panjang",
	})
	want(w.t, 201, answer.Status, answer.Body)
	token := decode(w.t, answer.Body)["token"].(string)
	profile, err := repository.Queries(w.ctx).GetProfileByHandle(w.ctx, handle)
	if err != nil {
		w.t.Fatal(err)
	}
	return w.signedIn(profile.UserID, handle, token)
}

func (w *town) signedIn(id int64, handle, token string) person {
	client := w.client.NewBrowser().WithIP(w.address()).WithToken(token)
	return person{Client: client, town: w, id: id, handle: handle, token: token}
}

// with gives a member an extra role and fields of expertise.
func (p person) with(role string, expertise ...string) person {
	p.town.t.Helper()
	q := repository.Queries(p.town.ctx)
	if err := q.GrantRole(p.town.ctx, queries.GrantRoleParams{UserID: p.id, RoleCode: role}); err != nil {
		p.town.t.Fatal(err)
	}
	for _, topic := range expertise {
		if err := q.AddExpertise(p.town.ctx, queries.AddExpertiseParams{UserID: p.id, Topic: topic}); err != nil {
			p.town.t.Fatal(err)
		}
	}
	return p
}

func (p person) post(path string, body map[string]any, status int) map[string]any {
	p.town.t.Helper()
	answer := p.PostJSON(community+path, body)
	want(p.town.t, status, answer.Status, path+" "+answer.Body)
	return decodeAny(p.town.t, answer.Body)
}

func (p person) put(path string, body map[string]any, status int) {
	p.town.t.Helper()
	answer := p.PutJSON(community+path, body)
	want(p.town.t, status, answer.Status, path+" "+answer.Body)
}

func (p person) remove(path string, status int) {
	p.town.t.Helper()
	answer := p.DeleteJSON(community + path)
	want(p.town.t, status, answer.Status, path+" "+answer.Body)
}

func (p person) read(path string, status int) string {
	p.town.t.Helper()
	answer := p.GetJSON(community + path)
	want(p.town.t, status, answer.Status, path+" "+answer.Body)
	return answer.Body
}

func decodeAny(t *testing.T, body string) map[string]any {
	t.Helper()
	if body == "" {
		return nil
	}
	return decode(t, body)
}

// ask publishes a question and returns its id.
func (p person) ask(title string, more map[string]any) string {
	p.town.t.Helper()
	form := map[string]any{"title": title, "body": title + " — isi soalan", "language": "ms", "topic": "grammar"}
	for key, value := range more {
		form[key] = value
	}
	return p.post("/questions", form, 201)["id"].(string)
}

// write adds an answer or comment and returns its id.
func (p person) write(under, kind, body string) string {
	p.town.t.Helper()
	root := "/contents/"
	if kind == "answers" {
		root = "/questions/"
	}
	return p.post(root+under+"/"+kind, map[string]any{"body": body}, 201)["id"].(string)
}

func lacks(t *testing.T, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(body, text) {
			t.Fatalf("%q must not be in the answer: %.600s", text, body)
		}
	}
}

// refused checks that the database itself rejects a change.
func (w *town) refused(what, statement string, values ...any) {
	w.t.Helper()
	err := db.Transaction(w.ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, statement, values...)
		return err
	})
	if err == nil {
		w.t.Errorf("the database accepted %s", what)
	}
}

func (w *town) number(statement string, values ...any) int64 {
	w.t.Helper()
	var found int64
	if err := db.From(w.ctx).QueryRowContext(w.ctx, statement, values...).Scan(&found); err != nil {
		w.t.Fatal(err)
	}
	return found
}

func (w *town) id(public string) int64 {
	return w.number("select id from community.contents where public_id = $1", public)
}

func TestCommunityIsClosedUnlessSwitchedOn(t *testing.T) {
	client := open(t)
	for _, path := range []string{"/questions", "/knowledge", "/members/ali"} {
		want(t, 404, client.GetJSON(community+path).Status, path)
	}
}

func TestPrivateAndUnlistedContentStaysPut(t *testing.T) {
	w := openTown(t)
	ali, siti, visitor := w.member("ali"), w.member("siti"), w.visitor()

	open := ali.ask("Soalan terbuka @siti", nil)
	private := ali.ask("Soalan sulit @siti", map[string]any{"visibility": "private"})
	unlisted := ali.ask("Soalan tersorok", map[string]any{"visibility": "unlisted"})
	draft := ali.ask("Soalan draf @siti", map[string]any{"draft": true})

	list := visitor.read("/questions", 200)
	contains(t, list, "Soalan terbuka")
	lacks(t, list, "sulit", "tersorok", "draf")
	lacks(t, visitor.read("/members/ali", 200), "sulit", "tersorok", "draf")
	visitor.read("/questions/"+unlisted, 200)
	for _, hidden := range []string{private, draft} {
		visitor.read("/questions/"+hidden, 404)
		siti.read("/questions/"+hidden, 404)
		siti.read("/contents/"+hidden+"/citations", 404)
		siti.post("/contents/"+hidden+"/bookmark", nil, 404)
		ali.read("/questions/"+hidden, 200)
	}
	// A mention in what siti cannot read tells her nothing.
	lacks(t, siti.read("/notifications", 200), "sulit", "draf")

	// What she saved or was told about goes from her view when it becomes private.
	siti.post("/contents/"+open+"/bookmark", nil, 204)
	contains(t, siti.read("/bookmarks", 200), "Soalan terbuka")
	contains(t, siti.read("/notifications", 200), "Soalan terbuka")
	ali.put("/contents/"+open, map[string]any{
		"title": "Soalan terbuka @siti", "body": "kini sulit", "topic": "grammar", "visibility": "private",
	}, 204)
	lacks(t, siti.read("/bookmarks", 200), "Soalan terbuka")
	after := siti.read("/notifications", 200)
	lacks(t, after, "Soalan terbuka")
	contains(t, after, `"unread":0`)
	lacks(t, visitor.read("/members/ali", 200), "Soalan terbuka")
}

func TestPrivateGroupsAndBannedMembers(t *testing.T) {
	w := openTown(t)
	ali := w.member("ali").with("teacher")
	budi, mod := w.member("budi"), w.member("mod").with("moderator")
	group := func(slug, visibility string) {
		ali.post("/groups", map[string]any{
			"slug": slug, "name": slug, "language": "ms", "kind": "class", "visibility": visibility,
		}, 204)
	}
	group("kelas-tutup", "private")
	group("kelas-buka", "public")

	secret := ali.ask("Rahsia kelas", map[string]any{"group": "kelas-tutup"})
	budi.read("/questions/"+secret, 404)
	mod.read("/questions/"+secret, 404)
	lacks(t, budi.read("/questions?group=kelas-tutup", 200), "Rahsia kelas")
	lacks(t, budi.read("/groups/kelas-tutup", 200), "members")

	// Once a member of the class reports it, a moderator may look at that text.
	budi.post("/groups/kelas-tutup/membership", nil, 200)
	budi.read("/questions/"+secret, 404) // only asked to join
	ali.put("/groups/kelas-tutup/members/budi", map[string]any{"status": "active"}, 204)
	budi.post("/contents/"+secret+"/reports", map[string]any{"reason": "abuse"}, 204)
	mod.read("/questions/"+secret, 200)
	contains(t, mod.read("/moderation/cases", 200), "Rahsia kelas")
	mod.post("/contents/"+secret+"/like", nil, 404) // looking is not taking part

	shared := ali.ask("Soalan kelas buka", map[string]any{"group": "kelas-buka"})
	budi.post("/groups/kelas-buka/membership", nil, 200)
	before := budi.write(shared, "answers", "Jawapan sebelum disekat")
	ali.put("/groups/kelas-buka/members/budi", map[string]any{"status": "banned"}, 204)

	budi.read("/questions/"+shared, 200)
	budi.post("/questions/"+shared+"/answers", map[string]any{"body": "lagi"}, 403)
	budi.post("/contents/"+before+"/comments", map[string]any{"body": "lagi"}, 403)
	budi.post("/contents/"+shared+"/like", nil, 403)
	budi.put("/contents/"+shared+"/vote", map[string]any{"value": 1}, 403)
	budi.post("/groups/kelas-buka/membership", nil, 403)
	budi.put("/contents/"+before, map[string]any{"body": "spam", "topic": "grammar", "visibility": "public"}, 403)
	budi.post("/questions", map[string]any{
		"title": "x", "body": "x", "language": "ms", "group": "kelas-buka",
	}, 403)
}

func TestThreadsCannotBeBroken(t *testing.T) {
	w := openTown(t)
	ali, siti := w.member("ali"), w.member("siti")

	first, second := ali.ask("Soalan pertama", nil), ali.ask("Soalan kedua", nil)
	answer := siti.write(first, "answers", "Jawapan")
	other := siti.write(second, "answers", "Jawapan lain")
	comment := siti.write(first, "comments", "Komen")
	article := ali.post("/articles", map[string]any{"title": "Artikel", "body": "Isi", "language": "ms"}, 201)["id"].(string)

	siti.post("/questions/"+article+"/answers", map[string]any{"body": "x"}, 422)
	ali.post("/contents/"+comment+"/accept", nil, 422)
	siti.post("/contents/"+answer+"/accept", nil, 403)
	ali.post("/contents/"+answer+"/accept", nil, 204)

	insert := `insert into community.contents (kind, author_id, root_id, language_code, body, status)
		values ('answer', $1, $2, 'ms', 'x', 'published')`
	w.refused("an answer under an article", insert, ali.id, w.id(article))
	w.refused("an answer under an answer", insert, ali.id, w.id(answer))
	w.refused("an accepted answer of another question",
		"update discussion.questions set accepted_answer_id = $1 where content_id = $2", w.id(other), w.id(first))
	w.refused("a comment as the accepted answer",
		"update discussion.questions set accepted_answer_id = $1 where content_id = $2", w.id(comment), w.id(first))
	w.refused("an answer turned into an article", "update community.contents set kind = 'article' where id = $1", w.id(answer))
	w.refused("an answer moved to another question",
		"update community.contents set root_id = $1 where id = $2", w.id(second), w.id(answer))
	w.refused("a comment on a text of another thread",
		"update discussion.comments set on_id = $1 where content_id = $2", w.id(other), w.id(comment))
}

func TestDeletingKeepsEvidence(t *testing.T) {
	w := openTown(t)
	ali, siti, mod := w.member("ali"), w.member("siti"), w.member("mod").with("moderator")

	mine := ali.ask("Teks yang dipadam penulis", nil)
	theirs := ali.ask("Teks yang dibuang moderator", nil)
	for _, id := range []string{mine, theirs} {
		siti.post("/contents/"+id+"/reports", map[string]any{"reason": "abuse"}, 204)
	}
	ali.put("/contents/"+mine, map[string]any{
		"title": "Sudah ditukar", "body": "bersih", "topic": "grammar", "visibility": "public",
	}, 204)
	ali.remove("/contents/"+mine, 204)

	queue := mod.read("/moderation/cases", 200)
	contains(t, queue, "Teks yang dipadam penulis — isi soalan", `"status":"deleted"`)
	siti.read("/questions/"+mine, 404)
	siti.read("/moderation/cases", 403)
	mod.put("/moderation/cases/"+mine, map[string]any{"action": "restore"}, 403)
	mod.put("/moderation/cases/"+mine, map[string]any{"action": "remove"}, 403)

	mod.put("/moderation/cases/"+theirs, map[string]any{"action": "remove"}, 204)
	siti.read("/questions/"+theirs, 404)
	ali.put("/contents/"+theirs, map[string]any{
		"title": "x", "body": "x", "topic": "grammar", "visibility": "public",
	}, 403)
	ali.remove("/contents/"+theirs, 403)
	mod.put("/moderation/cases/"+theirs, map[string]any{"action": "restore"}, 204)
	siti.read("/questions/"+theirs, 200)

	if got := w.number("select count(*) from moderation.reports"); got != 2 {
		t.Errorf("%d reports kept, want 2", got)
	}
	contains(t, mod.read("/moderation/log", 200), "content.delete", "moderation.remove", "moderation.restore")
	w.refused("erasing a published text", "delete from community.contents where id = $1", w.id(theirs))
	w.refused("changing the audit log", "update moderation.audit_log set action = 'x'")
	w.refused("erasing from the audit log", "delete from moderation.audit_log")
	w.refused("erasing a dictionary entry", "delete from lexicon.entries where id = 1")
}

func TestOnlyCheckedKnowledgeIsReference(t *testing.T) {
	w := openTown(t)
	ali := w.member("ali")
	editor, author := w.member("editor").with("editor"), w.member("penulis").with("editor")
	expert := w.member("pakar").with("expert", "grammar")

	write := func(p person, title, topic string) string {
		return p.post("/articles", map[string]any{"title": title, "body": "Isi " + title, "language": "ms", "topic": topic},
			201)["id"].(string)
	}
	text := write(ali, "Fail marfu", "grammar")
	words := write(ali, "Asal perkataan", "lexicon")

	contains(t, ali.read("/articles/"+text, 200), `"source":"community"`, `"verified":false`)
	lacks(t, ali.read("/knowledge", 200), "Fail marfu")

	// Sources: by the author, or by someone who may vouch for it.
	siti := w.member("siti")
	book := map[string]any{"kind": "book", "title": "Kitab Sibawaih", "locator": "1/23"}
	siti.post("/contents/"+text+"/citations", book, 403)
	ali.post("/contents/"+text+"/citations", book, 204)
	contains(t, siti.read("/contents/"+text+"/citations", 200), "Sibawaih")

	// Verification needs the right field and someone else's text.
	ali.post("/contents/"+text+"/verification", nil, 403)
	expert.post("/contents/"+words+"/verification", nil, 403)
	expert.post("/contents/"+text+"/verification", map[string]any{"note": "Disemak"}, 204)
	contains(t, ali.read("/articles/"+text, 200), `"verified":true`, `"source":"community"`)
	lacks(t, ali.read("/knowledge", 200), "Fail marfu")
	ali.put("/contents/"+text, map[string]any{
		"title": "Fail marfu", "body": "Diubah", "topic": "grammar", "visibility": "public",
	}, 204)
	contains(t, ali.read("/articles/"+text, 200), `"verified":false`)

	// Only an accepted proposal becomes reference knowledge, and nobody accepts their own.
	ask := func(p person, content string) string {
		return p.post("/proposals", map[string]any{
			"kind": "article", "language": "ms", "body": "Jadikan rujukan", "content_id": content,
		}, 201)["id"].(string)
	}
	proposal := ask(ali, text)
	lacks(t, ali.read("/knowledge", 200), "Fail marfu")
	ali.put("/proposals/"+proposal, map[string]any{"accept": true}, 403)
	own := write(author, "Tulisan editor", "grammar")
	author.put("/proposals/"+ask(ali, own), map[string]any{"accept": true}, 403)
	author.put("/proposals/"+ask(author, text), map[string]any{"accept": true}, 403)
	editor.put("/proposals/"+proposal, map[string]any{"accept": true}, 204)

	list := ali.read("/knowledge", 200)
	contains(t, list, "Fail marfu", `"source":"reference"`)
	var id string
	if err := db.From(w.ctx).QueryRowContext(w.ctx, "select public_id from knowledge.articles").Scan(&id); err != nil {
		t.Fatal(err)
	}
	contains(t, ali.read("/knowledge/"+id, 200), "Sibawaih")

	more := map[string]any{"kind": "website", "title": "Sumber tambahan", "url": "https://example.org"}
	ali.post("/knowledge/"+id+"/citations", more, 403)
	editor.post("/knowledge/"+id+"/citations", more, 204)
	contains(t, ali.read("/knowledge/"+id, 200), "Sumber tambahan")

	ali.remove("/knowledge/"+id, 403)
	answer := editor.DeleteJSON(community+"/knowledge/"+id, map[string]any{"reason": "Silap"})
	want(t, 204, answer.Status, answer.Body)
	lacks(t, ali.read("/knowledge", 200), "Fail marfu")
	ali.read("/knowledge/"+id, 404)
	contains(t, editor.read("/knowledge/"+id, 200), `"status":"withdrawn"`)
}

func TestLinguisticDataStartsUnverified(t *testing.T) {
	w := openTown(t)
	ali, expert := w.member("ali"), w.member("pakar").with("expert", "morphology")

	root := w.number("insert into morphology.roots (letters, origin) values ('ك ت ب', 'ai') returning id")
	status := func() string {
		var found string
		err := db.From(w.ctx).QueryRowContext(w.ctx,
			"select origin || ' ' || review_status from morphology.roots where id = $1", root).Scan(&found)
		if err != nil {
			t.Fatal(err)
		}
		return found
	}
	if got := status(); got != "ai unverified" {
		t.Fatal(got)
	}
	path := "/reviews/root/" + strconv.FormatInt(root, 10)
	ali.put(path, map[string]any{"status": "verified"}, 403)
	expert.put("/reviews/rule/1", map[string]any{"status": "verified"}, 403)
	expert.put(path, map[string]any{
		"status": "verified", "source": map[string]any{"kind": "book", "title": "Lisan al-Arab"},
	}, 204)
	if got := status(); got != "ai verified" {
		t.Fatal(got)
	}
	if w.number("select count(*) from morphology.roots where id = $1 and verified_by = $2 and source_id is not null",
		root, expert.id) != 1 {
		t.Error("who checked it and against what is not recorded")
	}
	if _, err := db.Exec(w.ctx, "update morphology.roots set letters = 'ك ت م' where id = $1", root); err != nil {
		t.Fatal(err)
	}
	if got := status(); got != "ai unverified" {
		t.Errorf("changed data stays %s", got)
	}
	analysis := w.number("insert into grammar.analyses (sentence) values ('جَاءَ') returning id")
	expert.with("expert", "grammar")
	expert.put("/reviews/analysis/"+strconv.FormatInt(analysis, 10), map[string]any{"status": "verified"}, 204)
	if _, err := db.Exec(w.ctx, "insert into grammar.analysis_tokens (analysis_id, position, token, irab) values ($1, 1, 'x', 'x')",
		analysis); err != nil {
		t.Fatal(err)
	}
	if w.number("select count(*) from grammar.analyses where id = $1 and review_status = 'unverified'", analysis) != 1 {
		t.Error("an analysis with new words stays verified")
	}
	w.refused("data marked verified by nobody", "update morphology.roots set review_status = 'verified' where id = $1", root)
}

func TestDeletingAnAccount(t *testing.T) {
	w := openTown(t)
	ali, siti := w.member("ali").with("teacher"), w.member("siti")

	public := ali.ask("Soalan yang orang lain guna", nil)
	private := ali.ask("Nota peribadi", map[string]any{"visibility": "private"})
	ali.ask("Draf saya", map[string]any{"draft": true})
	siti.write(public, "answers", "Jawapan siti")
	ali.post("/members/siti/follow", nil, 204)
	ali.post("/words/1/bookmark", nil, 204)
	ali.post("/groups", map[string]any{
		"slug": "kelas-ali", "name": "Kelas", "language": "ms", "kind": "class", "visibility": "public",
	}, 204)
	siti.post("/groups/kelas-ali/membership", nil, 200)
	if _, err := db.Exec(w.ctx, `insert into sessions (id, user_id, ip_address, user_agent, payload, last_activity)
		values ('s1', $1, '10.0.0.1', 'x', '', now())`, ali.id); err != nil {
		t.Fatal(err)
	}

	confirm := func(p person, password string, status int) {
		answer := p.DeleteJSON(community+"/account", map[string]any{"password": password})
		want(t, status, answer.Status, answer.Body)
	}
	confirm(w.visitor(), "rahsia-yang-panjang", 401)
	confirm(ali, "salah", 422)
	confirm(ali, "rahsia-yang-panjang", 204)
	ali.read("/notifications", 401)

	seen := siti.read("/questions/"+public, 200)
	contains(t, seen, "Deleted account", "Jawapan siti")
	lacks(t, seen, "ali@example.test", `"Ali"`)
	siti.read("/members/ali", 404)
	siti.read("/questions/"+private, 404)
	contains(t, siti.read("/groups/kelas-ali", 200), `"role":"owner"`)

	for what, left := range map[string]string{
		"the name or e-mail":   "select count(*) from identity.users where email = 'ali@example.test' or (id = $1 and name <> 'Deleted account')",
		"a key":                "select count(*) from identity.api_tokens where user_id = $1",
		"a session":            "select count(*) from sessions where user_id = $1",
		"a follow":             "select count(*) from social.follows where follower_id = $1",
		"a bookmark":           "select count(*) from social.bookmarks where user_id = $1",
		"a membership":         "select count(*) from community.group_members where user_id = $1",
		"a role":               "select count(*) from access.user_roles where user_id = $1",
		"an earlier wording":   "select count(*) from community.content_revisions where edited_by = $1",
		"the words of a draft": "select count(*) from community.contents where author_id = $1 and visibility = 'private' and body <> '[deleted]'",
		"a private title":      "select count(*) from community.contents where author_id = $1 and title in ('Draf saya', 'Nota peribadi')",
	} {
		if got := w.number(left, ali.id); got != 0 {
			t.Errorf("%s is left (%d)", what, got)
		}
	}
	if w.number("select count(*) from moderation.audit_log where action = 'account.delete'") != 1 {
		t.Error("the deletion is not in the audit log")
	}

	// The address is free again; the old handle is not inherited by mistake.
	w.member("ali")
}

func TestDeletingEverythingWritten(t *testing.T) {
	w := openTown(t)
	ali, siti := w.member("ali"), w.member("siti")
	public := ali.ask("Jangan tinggalkan apa-apa", nil)

	answer := ali.DeleteJSON(community+"/account", map[string]any{
		"password": "rahsia-yang-panjang", "erase_content": true,
	})
	want(t, 204, answer.Status, answer.Body)
	siti.read("/questions/"+public, 404)
	if w.number("select count(*) from community.contents where body like 'Jangan%' or title like 'Jangan%'") != 0 {
		t.Error("the words are still stored")
	}
}

func TestTheLastAdminStays(t *testing.T) {
	w := openTown(t)
	user := w.client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	err := access.Delete(w.ctx, user.ID, false)
	if err == nil {
		t.Fatal("the last admin was deleted")
	}
}
