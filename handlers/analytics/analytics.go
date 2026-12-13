// Package analytics serves the script that loads the visitor counter.
package analytics

import (
	"encoding/json"
	"fmt"

	"go.laravel.com/web"

	"app/services"
)

const loader = "(function(){var s=document.createElement('script');s.defer=true;s.src=%s;" +
	"s.setAttribute('data-website-id',%s);document.head.appendChild(s);})();"

// Show loads Umami when it is set up, and otherwise does nothing.
func Show(r *web.Request) *web.Response {
	umami := services.From(r).Umami

	script := "/* no visitor counter set up */"
	if umami.Script != "" && umami.Website != "" {
		source, err := json.Marshal(umami.Script)
		if err != nil {
			return web.Fail(err)
		}
		website, err := json.Marshal(umami.Website)
		if err != nil {
			return web.Fail(err)
		}
		script = fmt.Sprintf(loader, source, website)
	}

	return web.Text(script).
		WithHeader("Content-Type", "text/javascript; charset=utf-8").
		WithHeader("Cache-Control", "public, max-age=3600")
}
