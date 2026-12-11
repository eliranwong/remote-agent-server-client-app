//go:build embed_webui

package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var embeddedFS embed.FS

// FS returns the embedded web UI filesystem rooted at dist/.
func FS() fs.FS {
	sub, err := fs.Sub(embeddedFS, "dist")
	if err != nil {
		return nil
	}
	// Verify index.html exists so an empty dist/.gitkeep doesn't mask fallback behavior.
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil
	}
	return sub
}
