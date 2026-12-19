// Package resources holds the application's resources.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views holds the server-side templates.
var Views, _ = fs.Sub(files, "views")
