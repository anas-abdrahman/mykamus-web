package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/models"
)

func TestAWordIsStoredAsTerms(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)

	form := correction("Buku, Naskhah; Surat")
	form.Set("root", "ك ت ب")
	form.Set("examples[0][arabic]", "هٰذَا كِتَابٌ")
	form.Set("examples[0][malay]", "Ini sebuah buku")
	post(t, admin, "/admin/entries/1/revision", form, 302)
	post(t, admin, step(onlyRevision(t, client), "publish"), nil, 302)

	terms, err := model.Query[models.Term]().WhereEq("entry_id", 1).WhereEq("language", "ms").OrderBy("position").
		Get(client.Context())
	if err != nil || len(terms) != 3 || terms[2].Sense != 1 || terms[2].Text != "Surat" {
		t.Fatalf("terms = %+v (%v)", terms, err)
	}

	page := props(t, client.Get("/word/1").Body, "Word")
	detail, _ := page["detail"].(map[string]any)
	if detail["root"] != "ك ت ب" || len(list(detail["examples"])) != 1 || len(list(detail["malay_senses"])) != 2 {
		t.Errorf("detail = %v", detail)
	}
}

func TestVisitorReport(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)
	visitor := client.NewBrowser()

	post(t, visitor, "/word/1/report", url.Values{"message": {"Ejaan salah"}}, 201)
	post(t, visitor, "/word/1/report", url.Values{"message": {"beli ubat"}, "website": {"http://spam.test"}}, 201)
	post(t, visitor, "/word/99999999/report", url.Values{"message": {"x"}}, 404)

	reports := list(props(t, admin.Get("/admin/reports").Body, "admin/Reports")["reports"])
	if len(reports) != 1 {
		t.Fatalf("reports = %v", reports)
	}
	id := int(reports[0].(map[string]any)["id"].(float64))
	post(t, admin, "/admin/reports/"+strconv.Itoa(id)+"/resolve", nil, 302)
	if left := list(props(t, admin.Get("/admin/reports").Body, "admin/Reports")["reports"]); len(left) != 0 {
		t.Errorf("still open: %v", left)
	}
}

func TestDataChecks(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)

	page := props(t, admin.Get("/admin/check?problem=no_english").Body, "admin/Quality")
	if page["problem"] != "no_english" || len(list(page["results"])) == 0 {
		t.Errorf("check = %v", page["counts"])
	}
	overview, _ := props(t, admin.Get("/admin").Body, "admin/Entries")["overview"].(map[string]any)
	if overview["entries"].(float64) < 300 {
		t.Errorf("overview = %v", overview)
	}
	want(t, 200, admin.Get("/admin/check?problem=nonsense&page=999").Status, "")
}
