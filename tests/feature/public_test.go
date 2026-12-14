package feature_test

import (
	"net/url"
	"strings"
	"testing"
)

func TestPublicPages(t *testing.T) {
	client := open(t)

	home := client.Get("/")
	want(t, 200, home.Status, home.Body)
	page := props(t, home.Body, "Home")
	if page["query"] != "" || page["language"] != "ar" || page["result_count"] != 0.0 {
		t.Errorf("home = %v", page)
	}
	if cookies := home.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Errorf("a public page sets cookies: %v", cookies)
	}
	contains(t, home.Body, "SearchAction", "search_term_string", "/manifest.json",
		">MyKamus — Arabic · Malay · English Dictionary</title>")

	// The 26 entries that mean kitab, then those that mean a meaning given with it (buku).
	page = props(t, client.Get("/?query=kitab&language=ms").Body, "Home")
	count, _ := page["result_count"].(float64)
	if count <= 26 || len(list(page["results"])) != min(int(count), 30) || len(list(page["alternatives"])) != 0 ||
		len(list(page["similar"])) == 0 {
		t.Errorf("kitab: %v results, similar %v", page["result_count"], page["similar"])
	}
	page = props(t, client.Get("/?query="+url.QueryEscape("كتاب")).Body, "Home")
	if page["language"] != "ar" || len(list(page["results"])) == 0 {
		t.Error("Arabic is not searched as Arabic")
	}
	page = props(t, client.Get("/?query=a&language=en").Body, "Home")
	if len(list(page["results"])) != 30 || page["next_offset"] != 30.0 {
		t.Error("a long list offers no next page")
	}
	page = props(t, client.Get("/?query=maksimum&language=ar").Body, "Home")
	first, _ := list(page["alternatives"])[0].(map[string]any)
	if page["language"] != "ar" || first["code"] != "ms" || first["count"] != 13.0 {
		t.Errorf("alternatives = %v", page["alternatives"])
	}
	contains(t, client.Get("/?query=maksmum&language=ms").Body, `"Maksimum"`)

	word := client.Get("/word/41204-buku")
	want(t, 200, word.Status, word.Body)
	contains(t, word.Body, "application/ld+json", "DefinedTerm", `/og/41204-buku"`,
		"summary_large_image", `/word/41204-buku"`)
	if entry, _ := props(t, client.Get("/word/1").Body, "Word")["entry"].(map[string]any); entry["id"] != 1.0 {
		t.Error("the word page shows another entry")
	}

	for _, path := range []string{"/word/99999999", "/nope"} {
		missing := client.Get(path)
		want(t, 404, missing.Status, missing.Body)
		props(t, missing.Body, "Error")
		contains(t, missing.Body, "noindex")
		if missing.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: a missing page may be cached", path)
		}
	}

	if props(t, client.Get("/favorites?tab=history").Body, "Favorites")["tab"] != "history" {
		t.Error("favorites open on the wrong tab")
	}
	props(t, client.Get("/about").Body, "About")
	contains(t, client.Get("/privacy").Body, "Privacy Policy")
	props(t, client.Get("/developers").Body, "Developers")

	random := client.WithoutRedirects().Get("/random")
	if random.Status != 302 || !strings.HasPrefix(random.Header.Get("Location"), "/word/") {
		t.Errorf("random: %d %s", random.Status, random.Header.Get("Location"))
	}

	contains(t, client.Get("/sitemap.xml").Body, "https://kamus.test/sitemap/1")
	contains(t, client.Get("/sitemap/1").Body, "https://kamus.test/word/1-")
	want(t, 404, client.Get("/sitemap/99").Status, "")

	contains(t, client.Get("/manifest.json").Body, "standalone")
	contains(t, client.Get("/app-ads.txt").Body, "google.com, pub-4843117985594278, DIRECT")
	contains(t, client.Get("/analytics.js").Body, "no visitor counter")
	for _, path := range []string{"/sw.js", "/offline.html", "/up"} {
		want(t, 200, client.Get(path).Status, path)
	}
}

func TestSharePictures(t *testing.T) {
	client := open(t)

	picture := client.Get("/og/41204-buku")
	want(t, 200, picture.Status, picture.Body)
	if picture.Header.Get("Content-Type") != "image/png" || !strings.Contains(picture.Header.Get("Cache-Control"), "max-age") {
		t.Errorf("headers: %v", picture.Header)
	}
	want(t, 200, client.Get("/og").Status, "")
	want(t, 404, client.Get("/og/99999999-nope").Status, "")
}
