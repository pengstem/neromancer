// Package workbenchweb embeds the built workbench frontend.
package workbenchweb

import (
	"embed"
	"io/fs"
)

//go:embed bundled
var assets embed.FS

func Frontend() fs.FS {
	out, err := fs.Sub(assets, "bundled")
	if err != nil {
		panic(err)
	}
	return out
}
