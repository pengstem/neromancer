package workbenchweb

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

func TestRedBlackSampleServedByAppFrontend(t *testing.T) {
	serve := mygo.FileServer(Frontend())
	for _, tc := range []struct{ path, content string }{
		{"/samples/red-black-tree.html", "red-black-tree.mp4"},
		{"/samples/red-black-tree.mp4", "ftyp"},
		{"/samples/bezier.mp4", "ftyp"},
		{"/", "Neromancer 工作台"},
	} {
		w := httptest.NewRecorder()
		serve.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), tc.content) {
			t.Fatalf("%s: status %d, content missing", tc.path, w.Code)
		}
	}
}

func TestRegisteredClipIsOnlyServedWhileOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.mp4")
	if err := os.WriteFile(path, []byte("sample clip"), 0o600); err != nil {
		t.Fatal(err)
	}
	id, release := RegisterClip(path)
	defer release()
	serve := mygo.FileServer(Frontend())
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		serve.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/clips/"+id+".mp4", nil))
		return w
	}
	if w := get(); w.Code != http.StatusOK || w.Body.String() != "sample clip" {
		t.Fatal("registered video not served")
	}
	release()
	if w := get(); w.Code != http.StatusNotFound {
		t.Fatal("closed video is still exposed")
	}
}
