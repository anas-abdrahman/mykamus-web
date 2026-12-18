package feature_test

import (
	"net/url"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	client := open(t)

	get := func(path string, status int) string {
		t.Helper()
		response := client.Get(path)
		want(t, status, response.Status, response.Body)
		return response.Body
	}

	body := decode(t, get("/api/v1/search?query=kitab&language=ms&limit=5", 200))
	if body["total"] != 26.0 || len(list(body["results"])) != 5 || body["next_offset"] != 5.0 {
		t.Errorf("search = %v", body["total"])
	}
	contains(t, get("/api/v1/search?query=kitab&language=ms&offset=25", 200), `"next_offset":null`)
	contains(t, get("/api/v1/search?query="+url.QueryEscape("كتاب"), 200), `"language":"ar"`)
	// Without a language, Latin letters are Malay unless only the English meanings have them.
	contains(t, get("/api/v1/search?query=kitab", 200), `"language":"ms"`)
	english := decode(t, get("/api/v1/search?query=book", 200))
	if english["language"] != "en" || english["total"] == 0.0 {
		t.Errorf("search for book = %v in %v, want English results", english["total"], english["language"])
	}
	contains(t, get("/api/v1/search?query=a&language=en&limit=5000", 200), `"limit":100`)
	contains(t, get("/api/v1/search", 422), "query")
	get("/api/v1/search?query=kitab&language=fr", 422)

	if decode(t, get("/api/v1/words/41204", 200))["id"] != 41204.0 {
		t.Error("wrong entry")
	}
	contains(t, get("/api/v1/words/99999999", 404), `"message"`)
	contains(t, get("/api/v1/words/abc", 404), `"message"`)
	contains(t, get("/api/v1/nope", 404), `"message"`)
	if len(list(decode(t, get("/api/v1/words?ids=1,2,99999999", 200))["results"])) != 2 {
		t.Error("batch")
	}
	get("/api/v1/words", 422)

	suggestions := list(decode(t, get("/api/v1/suggest?query=bu&language=ms", 200))["suggestions"])
	if len(suggestions) == 0 {
		t.Error("no suggestions")
	}
	for _, word := range suggestions {
		if !strings.HasPrefix(strings.ToLower(word.(string)), "bu") {
			t.Errorf("suggestion %v", word)
		}
	}

	if len(list(decode(t, get("/api/v1/translate?query=book&from=en&to=ar", 200))["translations"])) == 0 {
		t.Error("no translation")
	}
	get("/api/v1/translate?query=book&from=en&to=en", 422)
	get("/api/v1/translate?query=book", 422)

	wrong := get("/api/v1/spellcheck?query=maksmum&language=ms", 200)
	contains(t, wrong, `"Maksimum"`, `"correct":false`)
	contains(t, get("/api/v1/spellcheck?query=maksimum&language=ms", 200), `"correct":true`)

	if client.Get("/api/v1/random").Header.Get("Cache-Control") != "no-store" {
		t.Error("random is cached")
	}
	stats := decode(t, get("/api/v1/stats", 200))
	if stats["entries"].(float64) < 300 || len(list(stats["languages"])) != 3 {
		t.Error("stats")
	}

	spec := get("/api/v1/openapi.json", 200)
	contains(t, spec, `"3.1.0"`, "https://kamus.test")
	paths := decode(t, spec)["paths"].(map[string]any)
	for _, path := range []string{"search", "words", "words/{id}", "suggest", "translate", "spellcheck", "random", "stats"} {
		if _, ok := paths["/api/v1/"+path]; !ok {
			t.Errorf("%s is not documented", path)
		}
	}

	shared := client.WithHeader("Origin", "https://example.org").Get("/api/v1/stats")
	if shared.Header.Get("Access-Control-Allow-Origin") != "*" || len(shared.Header.Values("Set-Cookie")) != 0 {
		t.Errorf("headers: %v", shared.Header)
	}
}

func TestRateLimit(t *testing.T) {
	client := open(t)
	for range 700 {
		if response := client.Get("/api/v1/stats"); response.Status == 429 {
			if response.Header.Get("Retry-After") == "" {
				t.Error("no Retry-After")
			}
			contains(t, response.Body, "Too Many Attempts.")
			return
		}
	}
	t.Fatal("the rate limit never applied")
}

func TestAWordCanBeReportedThroughTheAPI(t *testing.T) {
	client := open(t).WithHeader("Accept", "application/json")

	if response := client.PostJSON("/api/v1/words/41204/report", map[string]any{"message": "Ejaan salah"}); response.Status != 201 {
		t.Fatalf("report: %d %s", response.Status, response.Body)
	}
	if response := client.PostJSON("/api/v1/words/999999999/report", map[string]any{"message": "x"}); response.Status != 404 {
		t.Errorf("unknown word: %d", response.Status)
	}
}

// The developer page draws an example from every endpoint, so each one must have it.
func TestEveryEndpointInTheSpecHasAnExample(t *testing.T) {
	client := open(t)
	response := client.Get("/api/v1/openapi.json")
	want(t, 200, response.Status, response.Body)
	for path, item := range decode(t, response.Body)["paths"].(map[string]any) {
		get, ok := item.(map[string]any)["get"].(map[string]any)
		if !ok {
			t.Fatalf("%s: the developer page only draws GET endpoints", path)
		}
		success, _ := get["responses"].(map[string]any)["200"].(map[string]any)
		content, _ := success["content"].(map[string]any)
		body, _ := content["application/json"].(map[string]any)
		if body["example"] == nil {
			t.Errorf("%s has no example", path)
		}
		if get["description"] == nil {
			t.Errorf("%s has no description", path)
		}
		parameters, _ := get["parameters"].([]any)
		for _, one := range parameters {
			parameter := one.(map[string]any)
			if parameter["$ref"] == nil && parameter["description"] == nil {
				t.Errorf("%s: parameter %v has no description", path, parameter["name"])
			}
		}
	}
}
