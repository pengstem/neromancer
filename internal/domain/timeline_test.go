package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCardGapStopsGrowing(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		age  time.Duration
		want float32
	}{
		{0, 16},
		{6*24*time.Hour + 23*time.Hour, 16},
		{7 * 24 * time.Hour, 48},
		{14 * 24 * time.Hour, 96},
		{30 * 24 * time.Hour, 128},
		{400 * 24 * time.Hour, 128},
	}
	for _, tc := range cases {
		if got := CardGapDIP(now, now.Add(-tc.age)); got != tc.want {
			t.Fatalf("age %s: got %v want %v", tc.age, got, tc.want)
		}
	}
}

func TestCoverTranscriptKeepsOriginalWords(t *testing.T) {
	text := "今天练了音阶。\n\n然后去看了一眼乐谱。"
	spans, err := CoverTranscript(text, []string{"今天练了音阶。", "然后去看了一眼乐谱。"})
	if err != nil {
		t.Fatal(err)
	}
	if len(spans) != 2 || spans[0].Text != "今天练了音阶。" || spans[1].Text != "然后去看了一眼乐谱。" {
		t.Fatalf("spans = %#v", spans)
	}
	if _, err := CoverTranscript(text, []string{"今天练了音阶。"}); !errors.Is(err, timelineSplitError{}) {
		t.Fatalf("expected leftover text to fail, got %v", err)
	}
}

func TestSameAxisNameAndFirstMatch(t *testing.T) {
	if !SameAxisName("学钢琴", " 学钢琴 ") {
		t.Fatal("expected trimmed names to match")
	}
	axes := []TimelineAxis{
		{ID: "a", Name: "学钢琴"},
		{ID: "b", Name: "视唱练耳"},
	}
	got, ok := FirstMatchingAxis(axes, "视唱")
	if !ok || got.ID != "b" {
		t.Fatalf("got %#v ok=%v", got, ok)
	}
	got, ok = FirstMatchingAxis(axes, "学琴")
	if !ok || got.ID != "a" {
		t.Fatalf("subsequence should hit the first axis, got %#v", got)
	}
}

func TestCardsNewestFirstAndEvenPortraitSample(t *testing.T) {
	day := 24 * time.Hour
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cards := []TimelineCard{
		{ID: "old", AxisID: "busy", Body: "旧", CapturedAt: base, Seq: 1},
		{ID: "new", AxisID: "busy", Body: "新", CapturedAt: base.Add(10 * day), Seq: 2},
		{ID: "tie-early", AxisID: "busy", Body: "先写", CapturedAt: base.Add(10 * day), Seq: 3},
		{ID: "tie-late", AxisID: "busy", Body: "后写", CapturedAt: base.Add(10 * day), Seq: 4},
	}
	for i := 0; i < 6; i++ {
		cards = append(cards, TimelineCard{
			ID:         strings.Repeat("x", i+1),
			AxisID:     "busy",
			Body:       "忙",
			CapturedAt: base.Add(time.Duration(i+1) * day),
			Seq:        10 + i,
		})
	}
	cards = append(cards, TimelineCard{ID: "quiet", AxisID: "quiet", Body: "慢", CapturedAt: base, Seq: 1})
	ordered := CardsOnAxis(cards, "busy")
	if ordered[0].ID != "tie-late" {
		t.Fatalf("newest tie should be the later append, got %s", ordered[0].ID)
	}
	axes := []TimelineAxis{{ID: "busy", Name: "忙"}, {ID: "quiet", Name: "慢"}}
	spans := StratifiedPortraitSample(axes, cards)
	perAxis := map[string]int{}
	for _, span := range spans {
		perAxis[span.AxisID]++
		if span.Text == "" {
			t.Fatal("empty span")
		}
	}
	if perAxis["busy"] != 3 || perAxis["quiet"] != 1 {
		t.Fatalf("sample should not grow with the busy axis, got %#v", perAxis)
	}
}

func TestSectionTitlePrefersPlace(t *testing.T) {
	card := TimelineCard{
		CapturedAt: time.Date(2026, 3, 4, 9, 5, 0, 0, time.UTC),
		Place:      "琴房",
		EventName:  "学钢琴",
	}
	if got := card.SectionTitle(); got != "3月4日 09:05 · 琴房" {
		t.Fatalf("got %q", got)
	}
	card.Place = ""
	if got := card.SectionTitle(); got != "3月4日 09:05 · 学钢琴" {
		t.Fatalf("got %q", got)
	}
}
