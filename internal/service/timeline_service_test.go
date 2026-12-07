package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

func TestPlaceJoinsSameEventAndInheritsPlace(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	replies := []string{
		`{"segments":[{"text":"今天把音阶弹顺了。","event_name":"学钢琴","title":"手终于顺了"},{"text":"乐谱看了一眼。","event_name":"读谱","title":"谱子也翻了"}]}`,
		`{"segments":[{"text":"又弹了一遍音阶。","event_name":"学 钢琴","title":"又顺了一点"}]}`,
	}
	client := NewTimelineService(st, scriptedClient(t, replies))
	when := time.Date(2026, 3, 4, 9, 0, 0, 0, time.UTC)
	first, err := client.Place(context.Background(), domain.RawEvidence{
		ID:         "ev1",
		RawText:    "今天把音阶弹顺了。乐谱看了一眼。",
		ImagePath:  "/tmp/a.png",
		CapturedAt: when,
		Scene:      domain.SceneContext{Location: "琴房"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || first[0].Place != "琴房" || first[0].ImagePath == "" || first[1].ImagePath != "" {
		t.Fatalf("first cards = %#v", first)
	}
	if first[0].AxisID == first[1].AxisID {
		t.Fatal("different event names should open two axes")
	}
	second, err := client.Place(context.Background(), domain.RawEvidence{
		ID:         "ev2",
		RawText:    "又弹了一遍音阶。",
		CapturedAt: when.Add(48 * time.Hour),
		Scene:      domain.SceneContext{Location: "琴房"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if second[0].AxisID != first[0].AxisID || second[0].EventName != first[0].EventName {
		t.Fatalf("same event should use the original axis and name, got %+v", second[0])
	}
	axes, err := st.ListAxes()
	if err != nil || len(axes) != 2 {
		t.Fatalf("axes=%v err=%v", axes, err)
	}
	onPiano := domain.CardsOnAxis(mustCards(t, st), first[0].AxisID)
	if len(onPiano) != 2 || !onPiano[0].CapturedAt.After(onPiano[1].CapturedAt) {
		t.Fatalf("piano cards = %#v", onPiano)
	}
	if _, err := client.WritePortrait(context.Background(), false); err == nil {
		t.Fatal("portrait without permission should fail")
	}
}

func mustCards(t *testing.T, st *store.Store) []domain.TimelineCard {
	t.Helper()
	cards, err := st.ListCards()
	if err != nil {
		t.Fatal(err)
	}
	return cards
}

func scriptedClient(t *testing.T, replies []string) *ai.Client {
	t.Helper()
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n >= len(replies) {
			t.Error("unexpected extra AI call")
			http.Error(w, "unexpected call", http.StatusBadRequest)
			return
		}
		var req struct {
			Messages []struct{ Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 {
			t.Errorf("invalid chat request: %v", err)
			http.Error(w, "invalid chat request", http.StatusBadRequest)
			return
		}
		if n == 1 {
			events, _, _ := strings.Cut(req.Messages[1].Content, "\n\n")
			if !strings.HasPrefix(events, "【已有事件】") || !strings.Contains(events, "\"学钢琴\"") {
				t.Errorf("follow-up did not get the existing event: %s", req.Messages[1].Content)
			}
		}
		body := replies[n]
		n++
		payload, _ := json.Marshal(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":` + string(payload) + `}}]}`))
	}))
	t.Cleanup(srv.Close)
	return ai.NewClient(srv.URL, "sk-test", "deepseek-chat")
}
