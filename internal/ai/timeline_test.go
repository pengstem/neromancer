package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
)

func chatJSONClient(t *testing.T, reply string, wantPromptPart string, wantUserParts ...string) *Client {
	t.Helper()
	c := NewClient("https://api.example.com", "sk-test", "deepseek-chat")
	c.http.Transport = chatTestTransport(func(r *http.Request) (*http.Response, error) {
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if req.ResponseFormat["type"] != "json_object" {
			t.Fatalf("expected json mode, got %v", req.ResponseFormat)
		}
		prompt, _ := req.Messages[0].Content.(string)
		if !strings.Contains(prompt, "json") || !strings.Contains(prompt, wantPromptPart) {
			t.Fatalf("prompt missing required words: %s", prompt)
		}
		user, _ := req.Messages[1].Content.(string)
		for _, part := range wantUserParts {
			if !strings.Contains(user, part) {
				t.Errorf("user prompt missing %q: %s", part, user)
			}
		}
		w := httptest.NewRecorder()
		_, _ = w.WriteString(`{"choices":[{"finish_reason":"stop","message":{"content":` + jsonString(reply) + `}}]}`)
		return w.Result(), nil
	})
	return c
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestSplitTimelineRequiresVerbatimCover(t *testing.T) {
	chunks := []domain.TranscriptChunk{{StartMs: 0, Text: "今天把音阶弹顺了。"}, {StartMs: 4000, Text: "然后去看乐谱。"}}
	text, _ := domain.JoinTranscript(chunks)
	c := chatJSONClient(t, `{"segments":[{"text":"今天把音阶弹顺了。","event_name":"学钢琴","title":"手终于顺了"},{"text":"然后去看乐谱。","event_name":"读谱","title":"乐谱也看了一眼"}]}`, "原文")
	got, err := c.SplitTimeline(context.Background(), text, chunks)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].EventName != "学钢琴" || got[1].ChunkStartMs != 4000 {
		t.Fatalf("got %#v", got)
	}

	bad := chatJSONClient(t, `{"segments":[{"text":"今天把音阶弹顺了。","event_name":"学钢琴","title":"手终于顺了"}]}`, "原文")
	if _, err := bad.SplitTimeline(context.Background(), text, nil); err == nil {
		t.Fatal("expected a partial split to fail")
	}
}

func TestAnswerTimelineReadsDatedOriginals(t *testing.T) {
	c := chatJSONClient(t, `{"answer":"先把已经顺的音阶留住。"}`, "不要标出证据", "2026-03-04 09:00 · 今天把音阶弹顺了。", "2026-03-02 09:00 · 今天还弹不顺。")
	axes := []domain.TimelineAxis{{ID: "a", Name: "学钢琴"}}
	when := time.Date(2026, 3, 4, 9, 0, 0, 0, time.UTC)
	cards := []domain.TimelineCard{
		{ID: "c", AxisID: "a", Body: "今天把音阶弹顺了。", Title: "不要用这句标题", CapturedAt: when},
		{ID: "b", AxisID: "a", Body: "今天还弹不顺。", CapturedAt: when.Add(-48 * time.Hour)},
	}
	got, err := c.AnswerTimeline(context.Background(), "我下一步可以怎么学", axes, cards)
	if err != nil || got != "先把已经顺的音阶留住。" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestPortraitRejectsAMissingThread(t *testing.T) {
	spans := []domain.PortraitSpan{{ID: "c1", AxisID: "a", Text: "练了音阶"}, {ID: "c2", AxisID: "b", Text: "看了乐谱"}}
	c := chatJSONClient(t, `{"portrait":"你最近只顾着弹琴。","used_span_ids":["c1"]}`, "used_span_ids")
	if _, err := c.WritePortrait(context.Background(), spans); err == nil {
		t.Fatal("expected a portrait that drops a thread to fail")
	}
	ok := chatJSONClient(t, `{"portrait":"你一边把音阶练顺，一边肯去看乐谱。","used_span_ids":["c1","c2"]}`, "原话")
	got, err := ok.WritePortrait(context.Background(), spans)
	if err != nil || !strings.Contains(got, "乐谱") {
		t.Fatalf("got %q err=%v", got, err)
	}
}
