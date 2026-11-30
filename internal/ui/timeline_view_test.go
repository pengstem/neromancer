package ui

import (
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

func TestTopicTimelineCardOpensTheSamePostAtThatMoment(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.Local)
	if err := st.UpsertAxis(domain.TimelineAxis{ID: "axis_piano", Name: "学钢琴", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAxis(domain.TimelineAxis{ID: "axis_score", Name: "读谱", CreatedAt: now, UpdatedAt: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	cards := []domain.TimelineCard{
		{ID: "card_new", AxisID: "axis_piano", EvidenceID: "ev", Title: "手终于顺了", EventName: "学钢琴", Place: "琴房", Body: "今天把音阶弹顺了。", CapturedAt: now, Seq: 2},
		{ID: "card_old", AxisID: "axis_piano", EvidenceID: "ev", Title: "还在磕音阶", EventName: "学钢琴", Place: "琴房", Body: "昨天音阶还磕磕绊绊。", CapturedAt: now.Add(-8 * 24 * time.Hour), Seq: 1},
	}
	for _, card := range cards {
		if err := st.UpsertCard(card); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.AddRawEvidence(domain.RawEvidence{
		ID: "ev", NodeID: "orb_x", Modality: "text", RawText: "今天把音阶弹顺了。昨天音阶还磕磕绊绊。", CapturedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertNode(domain.IdeaNode{ID: "orb_x", Title: "学钢琴", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}

	app, err := NewApp(newOnboardingTestDeps(t, st, "https://api.deepseek.com", "sk-test"))
	if err != nil {
		t.Fatal(err)
	}
	app.ActiveSpace = SpaceArchive
	app.ArchiveMode = ArchiveTimeline
	app.ActiveTopic = "学钢琴"
	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)
	if !tt.HasText("学钢琴") || !tt.HasText("手终于顺了") {
		t.Fatalf("timeline missing topic or card, texts=%v", tt.Texts())
	}
	if tt.HasText("读谱") {
		// 读谱 has no moments, so it is not a topic and gets no chip.
		t.Fatalf("an empty axis should not show up as a topic, texts=%v", tt.Texts())
	}
	if err := tt.Click("手终于顺了"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("今天把音阶弹顺了。") || !tt.HasText("昨天音阶还磕磕绊绊。") {
		t.Fatalf("one axis should be one post, texts=%v", tt.Texts())
	}
	if !tt.HasText("琴房") {
		t.Fatalf("section title should keep the place, texts=%v", tt.Texts())
	}
}
