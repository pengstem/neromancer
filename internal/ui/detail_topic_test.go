package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
)

func TestDetailPutsOriginalWordsFirstAndMovesTopic(t *testing.T) {
	app, cleanup := newAuditTestApp(t)
	defer cleanup()

	app.SelectNode("orb_tulip")
	app.DetailSheetOpen = true
	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)

	words, ok := tt.Find("原话")
	if !ok {
		t.Fatalf("detail should open with the user's own words, texts=%v", tt.Texts())
	}
	ai, ok := tt.Find("AI 整理")
	if !ok || ai.Y <= words.Y {
		t.Fatalf("the AI's take must come after the original words, words=%+v ai=%+v", words, ai)
	}

	before := domain.ResolveIdeaFolder(app.NodeByID["orb_tulip"])
	var target string
	for _, tp := range app.Topics {
		if !domain.SameAxisName(tp.Name, before) {
			target = tp.Name
			break
		}
	}
	if target == "" {
		t.Fatalf("seed vault should hold more than one topic, got %+v", app.Topics)
	}

	if err := tt.Click("换个主题"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !app.TopicPickerOpen {
		t.Fatal("topic picker should open")
	}
	if err := tt.Click(target); err != nil {
		t.Fatalf("pick topic %q: %v (texts=%v)", target, err, tt.Texts())
	}
	settleAudit(tt)
	if got := domain.ResolveIdeaFolder(app.NodeByID["orb_tulip"]); !domain.SameAxisName(got, target) {
		t.Fatalf("idea should now live in %q, got %q", target, got)
	}
}

func TestDetailOpensWorkbenchSeededWithTheIdea(t *testing.T) {
	app, cleanup := newAuditTestApp(t)
	defer cleanup()

	app.SelectNode("orb_tulip")
	app.DetailSheetOpen = true
	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)

	app.DetailScroll.ScrollTo(0, 4000, ui.Animation{})
	settleAudit(tt)
	if r, ok := tt.Find("去画"); !ok || r.H <= 0 || r.Y+r.H > 892 {
		t.Fatalf("draw button should be reachable at the end of the detail, ok=%v rect=%+v", ok, r)
	}
	if err := tt.Click("去画"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !app.WorkbenchOpen || app.DetailSheetOpen {
		t.Fatalf("workbench should replace the detail sheet, workbench=%v detail=%v", app.WorkbenchOpen, app.DetailSheetOpen)
	}
	if app.WorkbenchDraft != app.NodeByID["orb_tulip"].Title {
		t.Fatalf("workbench should start from the idea's title, got %q", app.WorkbenchDraft)
	}
	app.closeWorkbench()
	settleAudit(tt)
	if !app.DetailSheetOpen {
		t.Fatal("closing the workbench should bring the idea back")
	}
}
