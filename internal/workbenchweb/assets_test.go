package workbenchweb

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

func TestRedBlackSampleServedByAppFrontend(t *testing.T) {
	serve := mygo.FileServer(Frontend())
	for _, tc := range []struct{ path, content string }{
		{"/samples/red-black-tree.html", "red-black-tree.mp4"},
		{"/samples/red-black-tree.mp4", "ftyp"},
		{"/", "Neromancer 工作台"},
	} {
		w := httptest.NewRecorder()
		serve.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), tc.content) {
			t.Fatalf("%s: status %d, content missing", tc.path, w.Code)
		}
	}
}
