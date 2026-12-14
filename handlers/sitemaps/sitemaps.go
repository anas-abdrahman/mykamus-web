// Package sitemaps lists the pages for search engines.
package sitemaps

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/modules/dictionary"
	"app/services"
)

// size is the number of words in one sitemap; the format allows 50,000 addresses.
const size = 40_000

const header = "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"

// Index lists the sitemaps.
func Index(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	url := config.From(r).App.URL

	var body strings.Builder
	body.WriteString(header + "<sitemapindex xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for page := 1; page <= (words.Len()+size-1)/size; page++ {
		fmt.Fprintf(&body, "<sitemap><loc>%s/sitemap/%d</loc></sitemap>\n", url, page)
	}
	body.WriteString("</sitemapindex>\n")
	return xml(body.String())
}

// Show is one sitemap of words.
func Show(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	page, ok := dictionary.Number(r.PathValue("page"))
	if !ok || page < 1 || page > int64((words.Len()+size-1)/size) {
		return web.Abort(http.StatusNotFound)
	}
	url := config.From(r).App.URL

	var body strings.Builder
	body.WriteString(header + "<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	if page == 1 {
		fmt.Fprintf(&body, "<url><loc>%s/</loc></url>\n", url)
	}
	for _, slug := range words.Slugs(int(page-1)*size, size) {
		fmt.Fprintf(&body, "<url><loc>%s/word/%s</loc></url>\n", url, slug)
	}
	body.WriteString("</urlset>\n")
	return xml(body.String())
}

func xml(body string) *web.Response {
	return web.Text(body).WithHeader("Content-Type", "application/xml; charset=utf-8")
}
