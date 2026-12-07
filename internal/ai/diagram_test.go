package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestComposeDiagramSendsOnlyThePromptAndValidates(t *testing.T) {
	fixture, err := os.ReadFile("../testdata/diagram.json")
	if err != nil {
		t.Fatal(err)
	}
	const prompt = "画一个 BFS 流程图"
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad request: %v", err)
			w.WriteHeader(400)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer diagram-test" ||
			req.ResponseFormat["type"] != "json_object" || len(req.Messages) != 2 || req.Messages[1].Content != `{"request":"画一个 BFS 流程图"}` {
			t.Errorf("unexpected diagram request: %+v", req)
		}
		if len(req.Messages) < 1 || !strings.Contains(req.Messages[0].Content.(string), "json") {
			t.Error("no JSON schema prompt")
		}
		body := "```json\n" + string(fixture) + "\n```"
		if n == 1 {
			body = `{"title":"broken","nodes":[],"edges":[],"script":"unexpected"}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"content": body}}}})
	}))
	defer server.Close()
	c := NewClient(server.URL, "", "model-for-test")
	if _, err := c.ComposeDiagram(context.Background(), prompt); !errors.Is(err, ErrMissingAPIKey) || requests.Load() != 0 {
		t.Fatalf("missing key must not call the API: %v", err)
	}
	c.UpdateCredentials(server.URL, "diagram-test", "model-for-test")
	d, err := c.ComposeDiagram(context.Background(), prompt)
	if err != nil || d.Title != "BFS 怎么走" || len(d.Nodes) != 4 || len(d.Edges) != 3 || requests.Load() != 2 {
		t.Fatalf("diagram=%+v calls=%d error=%v", d, requests.Load(), err)
	}
}
