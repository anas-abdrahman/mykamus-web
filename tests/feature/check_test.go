package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
)

// checked posts a text to the check and answers the language it was read in and its findings.
func checked(t *testing.T, client *laraveltest.Client, text, language string) (string, []map[string]any) {
	t.Helper()
	response := client.PostJSON("/check", map[string]any{"text": text, "language": language})
	want(t, 200, response.Status, response.Body)
	answer := decode(t, response.Body)
	findings := []map[string]any{}
	for _, each := range list(answer["findings"]) {
		finding, _ := each.(map[string]any)
		findings = append(findings, finding)
	}
	read, _ := answer["language"].(string)
	return read, findings
}

// finding is the finding of a rule, or nil.
func finding(findings []map[string]any, rule string) map[string]any {
	for _, each := range findings {
		if each["rule"] == rule {
			return each
		}
	}
	return nil
}

func TestCheckPage(t *testing.T) {
	client := open(t)
	page := props(t, client.Get("/check").Body, "Check")
	if page["most_characters"] != 2000.0 {
		t.Errorf("check page = %v", page)
	}

	empty := client.PostJSON("/check", map[string]any{"text": "  "})
	want(t, 422, empty.Status, empty.Body)
	long := client.PostJSON("/check", map[string]any{"text": strings.Repeat("a", 2001)})
	want(t, 422, long.Status, long.Body)
}

func TestCheckReadsEachLanguage(t *testing.T) {
	client := open(t)
	language, findings := checked(t, client, "Dia lebih besar dari saya.", "ms")
	daripada := finding(findings, "ms.syntax.daripada")
	if language != "ms" || daripada == nil || daripada["suggestion"] != "daripada" || daripada["engine"] != "syntax" {
		t.Errorf("Malay: %s %v", language, findings)
	}

	language, findings = checked(t, client, "He has a apple.", "en")
	article := finding(findings, "en.syntax.article")
	if language != "en" || article == nil || article["suggestion"] != "an" {
		t.Errorf("English: %s %v", language, findings)
	}

	// Arabic letters are read as Arabic whatever language is asked for.
	language, findings = checked(t, client, "هَلْ ذَهَبْتَ إِلَى الْمَدْرَسَةِ؟", "en")
	style := finding(findings, "ar.balaghah.style")
	if language != "ar" || style == nil || style["engine"] != "balaghah" || style["kind"] != "note" {
		t.Errorf("Arabic: %s %v", language, findings)
	}
}
