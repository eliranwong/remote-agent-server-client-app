//go:build !embed_webui

package webui

import "io/fs"

// FS returns nil when built without -tags embed_webui.
func FS() fs.FS {
	return nil
}
