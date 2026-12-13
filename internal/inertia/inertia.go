// Package inertia is the server side of the Inertia protocol (v3): a full HTML page on the first visit, JSON after.
package inertia

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"text/template"
	"time"
)

// Props is the data of a page.
type Props map[string]any

// Response is one page to show.
type Response struct {
	Component string
	Props     Props
	Head      []string // tags of the page's <head>
	Status    int      // 200 when zero
	// ClientOnly pages are never drawn on the server.
	ClientOnly bool
}

// Inertia renders pages into the root template.
type Inertia struct {
	Root   *template.Template // receives .Head, .Body and .Component
	Assets *Assets
	SSRURL string // empty: no server-side rendering
}

type page struct {
	Component string `json:"component"`
	Props     Props  `json:"props"`
	URL       string `json:"url"`
	Version   string `json:"version"`
}

// Is reports whether the request is a visit from inside the site.
func Is(r *http.Request) bool { return r.Header.Get("X-Inertia") == "true" }

// Render writes the page.
func (i *Inertia) Render(w http.ResponseWriter, r *http.Request, response Response) {
	status := response.Status
	if status == 0 {
		status = http.StatusOK
	}
	version := i.Assets.Version()
	w.Header().Add("Vary", "X-Inertia")

	// The browser has older files than the server: make it load the page afresh.
	if Is(r) && r.Method == http.MethodGet && r.Header.Get("X-Inertia-Version") != version {
		w.Header().Set("X-Inertia-Location", r.URL.RequestURI())
		w.WriteHeader(http.StatusConflict)
		return
	}

	props := Props{"errors": map[string]string{}, "head": response.Head}
	maps.Copy(props, response.Props)
	keepRequested(r, response.Component, props)

	data, err := json.Marshal(page{response.Component, props, r.URL.RequestURI(), version})
	if err != nil {
		fail(w, fmt.Errorf("encode page: %w", err))
		return
	}

	if Is(r) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Inertia", "true")
		w.WriteHeader(status)
		_, _ = w.Write(data)
		return
	}

	head := strings.Join(response.Head, "\n")
	body := fmt.Sprintf(`<script data-page="app" type="application/json">%s</script><div id="app"></div>`, data)
	if i.SSRURL != "" && !response.ClientOnly {
		if renderedHead, renderedBody, err := i.serverRender(r.Context(), data); err == nil {
			head, body = renderedHead, renderedBody
		} else {
			slog.Warn("server-side rendering failed, the page is drawn in the browser", "error", err)
		}
	}

	var html bytes.Buffer
	err = i.Root.Execute(&html, map[string]any{
		"Head": i.Assets.Tags(response.Component) + "\n" + head,
		"Body": body,
	})
	if err != nil {
		fail(w, fmt.Errorf("render page: %w", err))
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(html.Bytes())
}

var ssrClient = &http.Client{Timeout: 3 * time.Second}

func (i *Inertia) serverRender(ctx context.Context, data []byte) (head, body string, err error) {
	// While the Vite dev server runs it renders pages itself; in production a separate Node process does.
	address := i.SSRURL + "/render"
	if dev := i.Assets.devServer(); dev != "" {
		address = dev + "/__inertia_ssr"
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(data))
	if err != nil {
		return "", "", err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := ssrClient.Do(request)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("renderer answered %s", response.Status)
	}
	var rendered struct {
		Head []string `json:"head"`
		Body string   `json:"body"`
	}
	if err := json.NewDecoder(response.Body).Decode(&rendered); err != nil {
		return "", "", err
	}
	return strings.Join(rendered.Head, "\n"), rendered.Body, nil
}

// keepRequested applies a partial reload: only the props the page asked for again.
func keepRequested(r *http.Request, component string, props Props) {
	if !Is(r) || r.Header.Get("X-Inertia-Partial-Component") != component {
		return
	}
	only := r.Header.Get("X-Inertia-Partial-Data")
	except := r.Header.Get("X-Inertia-Partial-Except")

	for name := range props {
		if name == "errors" {
			continue
		}
		if only != "" && !slices.Contains(strings.Split(only, ","), name) ||
			except != "" && slices.Contains(strings.Split(except, ","), name) {
			delete(props, name)
		}
	}
}

func fail(w http.ResponseWriter, err error) {
	slog.Error("page failed", "error", err)
	http.Error(w, "Something went wrong", http.StatusInternalServerError)
}
