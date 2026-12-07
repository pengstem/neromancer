package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

func TestPlaneComposerKeepsDraftWhenChangingTools(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewApp(newOnboardingTestDeps(t, st, "https://api.example.com", "test-key"))
	if err != nil {
		t.Fatal(err)
	}
	a.openWorkbench()
	tt := newFastTester(a.RootView, 360, 720)
	if err := tt.Click("平面"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("生成草图") {
		t.Fatal("AI composer missing from plane mode")
	}
	a.planeDiagram.draft = "画一个流程图"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.planeDiagram.stop = cancel
	if err := tt.Click("动画"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if ctx.Err() == nil || a.planeDiagram.draft != "画一个流程图" || tt.HasText("生成草图") {
		t.Fatal("leaving plane should cancel only its request and keep the draft")
	}
}

func TestPlanePhoneUsesReviewRouteAndShortActions(t *testing.T) {
	for _, tc := range []struct {
		mode  workbenchMode
		phone bool
		url   string
	}{
		{workbenchPlane, true, "/#review"},
		{workbenchPlane, false, "/#sketch"},
		{workbenchModel, true, "/#model"},
		{workbenchModel, false, "/#model"},
	} {
		if got := workbenchToolURL(tc.mode, tc.phone); got != tc.url {
			t.Fatalf("route %q, want %q", got, tc.url)
		}
	}
	a := &App{}
	tt := newFastTester(func(c *ui.Context) { a.renderPlaneReview(c, a.Palette()) }, 360, 620)
	settleAudit(tt)
	for _, label := range []string{"批注", "编辑", "保存", "生成草图"} {
		if !tt.HasText(label) {
			t.Fatalf("missing action %q", label)
		}
	}
	for _, label := range []string{"想保留", "想改", "是否要改动", "分享文件", "复制网址"} {
		if tt.HasText(label) {
			t.Fatalf("unexpected prompt or secondary action %q on the canvas", label)
		}
	}
	a.planeReview.panel = planeReviewEdit
	a.planeReview.notes = []domain.PlaneNote{{ID: "note1", Text: "这里再写清楚点"}}
	settleAudit(tt)
	for _, label := range []string{"分享文件", "复制网址", "连同批注分享"} {
		if !tt.HasText(label) {
			t.Fatalf("missing handoff action %q", label)
		}
	}
	a.planeReview.panel = planeReviewNotes
	settleAudit(tt)
	if !tt.HasText("这里再写清楚点") || !tt.HasText("记下") {
		t.Fatal("note panel should show individual comments and the capture action")
	}
	if err := tt.Click("返回草图"); err != nil {
		t.Fatal(err)
	}
	if a.planeReview.panel != planeReviewCanvas {
		t.Fatal("close should return to the drawing")
	}
}

func TestPlaneExportBridgeIsReviewOnly(t *testing.T) {
	for _, write := range []bool{false, true} {
		script := planeReadScript(write)
		if !strings.Contains(script, `host === 'mygo.localhost'`) || !strings.Contains(script, `hash === '#review'`) ||
			strings.Contains(script, `'#sketch'`) || strings.Contains(script, `'#model'`) {
			t.Fatal("native handoff must read only the local read-only view")
		}
	}
}

func TestDiagramInsertUsesDataAndGuardsAppOrigin(t *testing.T) {
	const label = `</script>";window.alert(1)`
	script, err := planeInsertScript(planeInsertion{ID: "VVV", Diagram: domain.Diagram{Title: label}})
	if err != nil || strings.Contains(script, label) || strings.Contains(script, "</script>") ||
		!strings.Contains(script, `\u003c/script\u003e\";window.alert(1)`) || !strings.Contains(script, `host === 'mygo.localhost'`) {
		t.Fatal("diagram labels must be encoded as data and sent only to the app canvas")
	}
}
