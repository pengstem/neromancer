// Package workbenchweb embeds the built workbench frontend.
package workbenchweb

import (
	"crypto/rand"
	"embed"
	"io/fs"
	"os"
	"strings"
	"sync"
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

// SampleCover returns a bundled poster for a native sample card.
func SampleCover(name string) []byte {
	data, _ := assets.ReadFile("samples/" + name + "-cover.png")
	return data
}

// Only clips explicitly opened by the app are exposed to the local player.
// The browser receives an opaque name, never a filesystem path.
var openClips sync.Map

func RegisterClip(path string) (id string, release func()) {
	id = rand.Text()
	name := "clips/" + id + ".mp4"
	openClips.Store(name, path)
	return id, func() { openClips.Delete(name) }
}

// Keep hand-maintained sample assets separate from Vite's generated bundle.
type frontendFS struct{ fs.FS }

func (f frontendFS) Open(name string) (fs.File, error) {
	if strings.HasPrefix(name, "clips/") {
		if clip, ok := openClips.Load(name); ok {
			return os.Open(clip.(string))
		}
		return nil, fs.ErrNotExist
	}
	if strings.HasPrefix(name, "samples/") {
		return assets.Open(name)
	}
	return f.FS.Open(name)
}
