// Package head builds the tags of a page's <head>. Inertia keeps them current as visitors move between pages.
package head

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
)

// SiteDescription is used by pages without one of their own.
const SiteDescription = "Free online Arabic–Malay–English dictionary with more than 79,000 entries. Search in three languages, with diacritics and pronunciation."

// Image is the picture other apps show when a link is shared.
type Image struct{ Path, Alt string }

// Page is what one page says about itself. Empty fields fall back to the site's own.
type Page struct {
	Title       string // shown as "Title — MyKamus"
	ExactTitle  string // shown as it is
	Description string
	Robots      string
	Image       Image
	Schema      any // structured data for search engines
	// Private pages have no description, canonical address or share card.
	Private bool
	// Error pages have no canonical address.
	Error bool
}

// Site is what every page shares.
type Site struct{ Name, URL string }

// Tags renders the page's head for the given path.
func (s Site) Tags(page Page, path string) []string {
	title := page.ExactTitle
	if title == "" {
		title = s.Name
		if page.Title != "" {
			title = page.Title + " — " + s.Name
		}
	}
	description := page.Description
	if description == "" {
		description = SiteDescription
	}
	image := page.Image
	if image.Path == "" {
		image = Image{Path: "/og", Alt: "MyKamus: Arabic, Malay and English dictionary"}
	}

	tags := []string{fmt.Sprintf(`<title data-inertia="title">%s</title>`, html.EscapeString(title))}
	meta := func(attribute, key, id, content string) {
		tags = append(tags, fmt.Sprintf(`<meta data-inertia="%s" %s="%s" content="%s">`,
			id, attribute, key, html.EscapeString(content)))
	}

	robots := func() {
		if page.Robots != "" {
			meta("name", "robots", "robots", page.Robots)
		}
	}
	if page.Private {
		robots()
		return tags
	}

	meta("name", "description", "description", description)
	if !page.Error {
		canonical := s.URL
		if path != "/" {
			canonical += path
		}
		tags = append(tags, fmt.Sprintf(`<link data-inertia="canonical" rel="canonical" href="%s">`, html.EscapeString(canonical)))
	}
	robots()
	meta("property", "og:type", "og:type", "website")
	meta("property", "og:site_name", "og:site_name", s.Name)
	meta("property", "og:title", "og:title", title)
	meta("property", "og:description", "og:description", description)
	meta("property", "og:image", "og:image", s.URL+image.Path)
	meta("property", "og:image:type", "og:image:type", "image/png")
	meta("property", "og:image:width", "og:image:width", "1200")
	meta("property", "og:image:height", "og:image:height", "630")
	meta("property", "og:image:alt", "og:image:alt", image.Alt)
	meta("name", "twitter:card", "twitter:card", "summary_large_image")
	meta("name", "twitter:title", "twitter:title", title)
	meta("name", "twitter:description", "twitter:description", description)
	meta("name", "twitter:image", "twitter:image", s.URL+image.Path)
	meta("name", "twitter:image:alt", "twitter:image:alt", image.Alt)

	if page.Schema != nil {
		// json.Marshal escapes <, > and &, so the data cannot close the script tag.
		if data, err := json.Marshal(page.Schema); err == nil {
			sum := sha256.Sum256(data)
			tags = append(tags, fmt.Sprintf(`<script data-inertia="schema:%x" type="application/ld+json">%s</script>`,
				sum[:8], data))
		}
	}
	return tags
}
