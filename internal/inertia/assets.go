package inertia

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

const entryPoint = "resources/js/app.tsx"

// Assets links a page to its scripts and styles: from the Vite dev server while it runs (public/hot), otherwise from
// the build in public/build.
type Assets struct {
	Public string // the public directory

	once     sync.Once
	manifest map[string]chunk
	version  string
}

type chunk struct {
	File    string   `json:"file"`
	CSS     []string `json:"css"`
	Imports []string `json:"imports"`
}

func (a *Assets) load() {
	a.once.Do(func() {
		data, err := os.ReadFile(filepath.Join(a.Public, "build", "manifest.json"))
		if err != nil {
			slog.Warn("no built assets: run npm run build", "error", err)
			return
		}
		if err := json.Unmarshal(data, &a.manifest); err != nil {
			slog.Error("unreadable asset manifest", "error", err)
			return
		}
		a.version = fmt.Sprintf("%x", sha256.Sum256(data))[:16]
	})
}

// Version changes with every build, so open pages reload after a deploy.
func (a *Assets) Version() string {
	if a.devServer() != "" {
		return "dev"
	}
	a.load()
	return a.version
}

// Tags are the <link> and <script> tags of a page component.
func (a *Assets) Tags(component string) string {
	page := "resources/js/pages/" + component + ".tsx"

	if server := a.devServer(); server != "" {
		return fmt.Sprintf(`<script type="module">
import RefreshRuntime from '%[1]s/@react-refresh'
RefreshRuntime.injectIntoGlobalHook(window)
window.$RefreshReg$ = () => {}
window.$RefreshSig$ = () => (type) => type
window.__vite_plugin_react_preamble_installed__ = true
</script>
<script type="module" src="%[1]s/@vite/client"></script>
<script type="module" src="%[1]s/%[2]s"></script>
<script type="module" src="%[1]s/%[3]s"></script>`, server, entryPoint, page)
	}

	a.load()
	var styles, preloads, scripts []string
	visited := map[string]bool{}
	add := func(list *[]string, tag string) {
		if !slices.Contains(*list, tag) {
			*list = append(*list, tag)
		}
	}
	var visit func(name string, entry bool)
	visit = func(name string, entry bool) {
		found, ok := a.manifest[name]
		if !ok || visited[name] {
			return
		}
		visited[name] = true
		for _, style := range found.CSS {
			add(&styles, fmt.Sprintf(`<link rel="stylesheet" href="/build/%s">`, style))
		}
		if entry {
			add(&scripts, fmt.Sprintf(`<script type="module" src="/build/%s"></script>`, found.File))
		} else if strings.HasSuffix(found.File, ".js") {
			add(&preloads, fmt.Sprintf(`<link rel="modulepreload" href="/build/%s">`, found.File))
		}
		for _, imported := range found.Imports {
			visit(imported, false)
		}
	}
	visit(entryPoint, true)
	visit(page, true)

	return strings.Join(slices.Concat(styles, preloads, scripts), "\n")
}

func (a *Assets) devServer() string {
	address, err := os.ReadFile(filepath.Join(a.Public, "hot"))
	if err != nil {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(string(address)), "/")
}
