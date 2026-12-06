// Package workbenchweb embeds the built workbench frontend.
package workbenchweb

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed bundled samples
var assets embed.FS

func Frontend() fs.FS {
	out, err := fs.Sub(assets, "bundled")
	if err != nil {
		panic(err)
	}
	return frontendFS{out}
}

// RedBlackCover returns the poster used by the native sample card.
func RedBlackCover() []byte {
	data, _ := assets.ReadFile("samples/red-black-tree-cover.png")
	return data
}

// Keep hand-maintained sample assets separate from Vite's generated bundle.
type frontendFS struct{ fs.FS }

func (f frontendFS) Open(name string) (fs.File, error) {
	if strings.HasPrefix(name, "samples/") {
		return assets.Open(name)
	}
	return f.FS.Open(name)
}
