package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

func TestDeepSeekVisualKeepsExactParentAndHistoryOnDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vault.json")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	original := domain.RawEvidence{ID: "raw_1", NodeID: "note_1", Modality: "text", RawText: "只是我原来的记录。", CapturedAt: time.Now().UTC().Truncate(time.Second)}
	if err := st.AddRawEvidence(original); err != nil {
		t.Fatal(err)
	}
	fixture := storyboardFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct{ Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.Messages) != 2 {
			t.Errorf("invalid chat body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var input struct {
			Request  string
			Previous *ai.StoryboardReference
		}
		if err := json.Unmarshal([]byte(payload.Messages[1].Content), &input); err != nil {
			t.Errorf("bad storyboard input: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		board := fixture.Clone()
		switch input.Request {
		case "画两个球交换位置":
			if input.Previous != nil {
				t.Error("new work should not send a previous version")
			}
		case "第二版把球换成红色", "从第一版改成金色":
			if input.Previous == nil || input.Previous.Version.Number != 1 || !reflect.DeepEqual(input.Previous.Version.Storyboard, &fixture) {
				t.Errorf("wrong base version sent to DeepSeek: %+v", input.Previous)
			}
			if input.Request == "从第一版改成金色" {
				board.Frames[0].Items[1].Color = "gold"
			} else {
				board.Frames[0].Items[1].Color = "rose"
			}
		default:
			t.Errorf("unrecognized user request: %q", input.Request)
		}
		b, _ := json.Marshal(board)
		writeStoryboardCompletion(w, string(b))
	}))
	defer server.Close()

	ctx := context.Background()
	s := NewDeepSeekVisualService(st, ai.NewClient(server.URL, "test-key", "test-model"))
	art, err := s.Generate(ctx, "画两个球交换位置", VisualOptions{})
	if err != nil || art.ID == "" || len(art.Versions) != 1 || art.Versions[0].Storyboard == nil {
		t.Fatalf("generate = %+v, %v", art, err)
	}
	// The UI must not be able to mutate a stored frame by modifying its copy.
	art.Versions[0].Storyboard.Frames[0].Items[3].Lit[0] = 5
	if _, err := s.Revise(ctx, art.ID, 1, "第二版把球换成红色", VisualOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UseVersion(art.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Revise(ctx, art.ID, 1, "从第一版改成金色", VisualOptions{}); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := reopened.GetVisual(art.ID)
	if err != nil || got.Current != 3 || len(got.Versions) != 3 {
		t.Fatalf("reopened work = %+v, %v", got, err)
	}
	for i, v := range got.Versions {
		if v.Number != i+1 || (i > 0 && v.Parent != 1) || v.Storyboard.Frames[0].Items[1].Color != []domain.StoryColor{"blue", "rose", "gold"}[i] {
			t.Fatalf("wrong saved version: %+v", v)
		}
	}
	if got.Versions[0].Storyboard.Frames[0].Items[3].Lit[0] != 0 {
		t.Fatal("editing a returned storyboard changed the original")
	}
	evs, err := reopened.ListEvidencesByNode(original.NodeID)
	if err != nil || len(evs) != 1 || !reflect.DeepEqual(evs[0], original) {
		t.Fatalf("raw evidence changed: %+v, %v", evs, err)
	}
}

func TestDeepSeekVisualRequiresCredentialsButExampleIsOffline(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	s := NewDeepSeekVisualService(st, ai.NewClient("https://api.example.com", "", "test-model"))
	ctx := context.Background()
	if _, err := s.Generate(ctx, "演示全排列", VisualOptions{}); !errors.Is(err, ai.ErrMissingAPIKey) {
		t.Fatalf("expected missing key, not a silent fallback: %v", err)
	}
	art, err := s.Generate(ctx, "", VisualOptions{Example: true})
	if err != nil || len(art.Versions) != 1 || art.Versions[0].Storyboard != nil || art.Versions[0].StepCount() != 6 {
		t.Fatalf("offline lesson = %+v, %v", art, err)
	}
	if list, err := s.List(); err != nil || len(list) != 1 {
		t.Fatalf("only the explicit sample should have been saved: %+v, %v", list, err)
	}
}

func TestDeepSeekVisualCancelAbortsRequestWithoutSaving(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	aborted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		close(started)
		select {
		case <-r.Context().Done():
			close(aborted)
		case <-time.After(3 * time.Second):
			w.WriteHeader(http.StatusGatewayTimeout)
		}
	}))
	defer server.Close()
	s := NewDeepSeekVisualService(st, ai.NewClient(server.URL, "test-key", "test-model"))
	ctx, stop := context.WithTimeout(context.Background(), 4*time.Second)
	defer stop()
	task := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		_, err := s.Generate(ctx, "画两个小球", VisualOptions{NotifyTask: func(id string) { task <- id }})
		done <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("no DeepSeek request started")
	}
	if err := s.Cancel(<-task); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want cancellation", err)
	}
	select {
	case <-aborted:
	case <-ctx.Done():
		t.Fatal("server did not observe cancellation")
	}
	if list, err := s.List(); err != nil || len(list) != 0 {
		t.Fatalf("canceled generation left a saved work: %+v, %v", list, err)
	}
}

func storyboardFixture(t testing.TB) domain.Storyboard {
	t.Helper()
	raw, err := os.ReadFile("../testdata/storyboard.json")
	if err != nil {
		t.Fatal(err)
	}
	var board domain.Storyboard
	if err := json.Unmarshal(raw, &board); err != nil {
		t.Fatal(err)
	}
	return board
}

func writeStoryboardCompletion(w http.ResponseWriter, content string) {
	_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
		"finish_reason": "stop",
		"message":       map[string]string{"content": content},
	}}})
}
