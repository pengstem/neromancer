package service

import (
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

func newTopicStore(t *testing.T) (*store.Store, *OrganizeService) {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st, NewOrganizeService(st)
}

func mustDo(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestTopicMomentsShowSplitCapturesOnlyAsSlices(t *testing.T) {
	st, org := newTopicStore(t)
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.Local)

	mustDo(t, st.UpsertNode(domain.IdeaNode{ID: "n_piano", Folder: "学钢琴", Title: "手终于顺了", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.UpsertNode(domain.IdeaNode{ID: "n_vase", Folder: "阳台植物", Title: "蓝色花瓶", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.AddRawEvidence(domain.RawEvidence{ID: "ev_short", NodeID: "n_vase", Modality: "text", RawText: "花瓶要蓝的", CapturedAt: now.Add(-time.Hour)}))
	mustDo(t, st.AddRawEvidence(domain.RawEvidence{ID: "ev_long", NodeID: "n_piano", Modality: "voice", RawText: "今天把音阶弹顺了。顺便给郁金香换了水。", CapturedAt: now}))

	mustDo(t, st.UpsertAxis(domain.TimelineAxis{ID: "ax_piano", Name: "学钢琴", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.UpsertAxis(domain.TimelineAxis{ID: "ax_plant", Name: "阳台植物", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.UpsertCard(domain.TimelineCard{ID: "c1", AxisID: "ax_piano", EvidenceID: "ev_long", Title: "手顺了", Body: "今天把音阶弹顺了。", CapturedAt: now, Seq: 1}))
	mustDo(t, st.UpsertCard(domain.TimelineCard{ID: "c2", AxisID: "ax_plant", EvidenceID: "ev_long", Title: "换水", Body: "顺便给郁金香换了水。", CapturedAt: now, Seq: 2}))

	all, err := org.TopicMoments("")
	mustDo(t, err)
	if len(all) != 3 {
		t.Fatalf("want 2 slices + 1 whole capture, got %d: %+v", len(all), all)
	}
	for _, m := range all {
		if m.EvidenceID == "ev_long" && m.CardID == "" {
			t.Fatalf("a split capture must not also show whole: %+v", m)
		}
	}

	plants, err := org.TopicMoments("阳台植物")
	mustDo(t, err)
	if len(plants) != 2 || plants[0].CardID != "c2" || plants[1].EvidenceID != "ev_short" {
		t.Fatalf("plant topic should hold the slice and the short note, newest first: %+v", plants)
	}

	topics, err := org.ListTopics()
	mustDo(t, err)
	if len(topics) != 2 || topics[0].Name != "学钢琴" && topics[0].Name != "阳台植物" {
		t.Fatalf("unexpected topics %+v", topics)
	}
	counts := map[string]int{}
	for _, tp := range topics {
		counts[tp.Name] = tp.Count
	}
	if counts["阳台植物"] != 2 || counts["学钢琴"] != 1 {
		t.Fatalf("unexpected topic counts %+v", counts)
	}
}

func TestMoveToTopicReusesNameAndCarriesItsSlices(t *testing.T) {
	st, org := newTopicStore(t)
	now := time.Date(2026, 11, 30, 20, 0, 0, 0, time.Local)

	mustDo(t, st.UpsertNode(domain.IdeaNode{ID: "n1", Folder: "随手记", Title: "音阶", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.UpsertNode(domain.IdeaNode{ID: "n2", Folder: "学 钢琴", Title: "节拍器", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.AddRawEvidence(domain.RawEvidence{ID: "e1", NodeID: "n1", Modality: "voice", RawText: "音阶顺了。另外想换个书架。", CapturedAt: now}))
	mustDo(t, st.AddRawEvidence(domain.RawEvidence{ID: "e2", NodeID: "n2", Modality: "text", RawText: "买个节拍器", CapturedAt: now}))
	mustDo(t, st.UpsertAxis(domain.TimelineAxis{ID: "ax_misc", Name: "随手记", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.UpsertAxis(domain.TimelineAxis{ID: "ax_shelf", Name: "书架", CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.UpsertCard(domain.TimelineCard{ID: "c_scale", AxisID: "ax_misc", EvidenceID: "e1", Title: "音阶", Body: "音阶顺了。", CapturedAt: now, Seq: 1}))
	mustDo(t, st.UpsertCard(domain.TimelineCard{ID: "c_shelf", AxisID: "ax_shelf", EvidenceID: "e1", Title: "书架", Body: "另外想换个书架。", CapturedAt: now, Seq: 2}))

	moved, err := org.MoveToTopic("n1", "学钢琴")
	mustDo(t, err)
	if moved.Folder != "学 钢琴" {
		t.Fatalf("moving should reuse the existing topic's spelling, got %q", moved.Folder)
	}

	piano, err := org.TopicMoments("学钢琴")
	mustDo(t, err)
	ids := map[string]bool{}
	for _, m := range piano {
		ids[m.CardID+m.EvidenceID] = true
	}
	if !ids["c_scalee1"] || !ids["e2"] {
		t.Fatalf("piano topic should now hold the moved slice and the other note: %+v", piano)
	}
	shelf, err := org.TopicMoments("书架")
	mustDo(t, err)
	if len(shelf) != 1 || shelf[0].CardID != "c_shelf" {
		t.Fatalf("a slice that went to another topic must stay there: %+v", shelf)
	}

	if _, err := org.MoveToTopic("n1", "  "); err == nil {
		t.Fatal("empty topic name should be refused")
	}
}

func TestTopicsFallBackToInferredFolderForOldIdeas(t *testing.T) {
	st, org := newTopicStore(t)
	now := time.Now()
	mustDo(t, st.UpsertNode(domain.IdeaNode{ID: "old", Title: "一本旧书", Visual: domain.VisualMotif{MotifType: domain.IconKeyBook}, CreatedAt: now, UpdatedAt: now}))
	mustDo(t, st.AddRawEvidence(domain.RawEvidence{ID: "e", NodeID: "old", Modality: "text", RawText: "读完了", CapturedAt: now}))
	topics, err := org.ListTopics()
	mustDo(t, err)
	if len(topics) != 1 || topics[0].Name != "阅读与随笔摘录" {
		t.Fatalf("ideas without a folder should land in their inferred topic, got %+v", topics)
	}
}
