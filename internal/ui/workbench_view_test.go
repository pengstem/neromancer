package ui

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/service"
	"github.com/pengstem/neromancer/internal/store"
)

func TestWorkbenchDialSitsLeftOfTheTimeline(t *testing.T) {
	if !hitSideDial(-36, 27, 1) {
		t.Fatal("timeline circle")
	}
	if hitSideDial(-36, 27, 2) {
		t.Fatal("workbench circle should not cover the timeline circle")
	}
	if !hitSideDial(-96, 27, 2) {
		t.Fatal("workbench circle")
	}
	if hitSideDial(27, 27, 1) || hitSideDial(27, 27, 2) {
		t.Fatal("neither circle should cover the plus")
	}
}

func TestWorkbenchSwitchesToolsWithoutLosingAnimation(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(newOnboardingTestDeps(t, st, "https://api.deepseek.com", "sk-test"))
	if err != nil {
		t.Fatal(err)
	}
	app.openWorkbench()
	app.WorkbenchDraft = "排列"
	app.WorkbenchPlaying = true
	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)
	for _, tab := range []struct{ name, text string }{
		{"平面", "Excalidraw · 草稿存在本机，重要作品请从菜单导出。"},
		{"3D", "混元生 3D 尚未接入，当前只能预览内置样例。"},
		{"动画", "做动画"},
	} {
		if err := tt.Click(tab.name); err != nil {
			t.Fatal(err)
		}
		settleAudit(tt)
		if !tt.HasText(tab.text) {
			t.Fatalf("%s: missing %q; texts=%v", tab.name, tab.text, tt.Texts())
		}
	}
	if app.WorkbenchDraft != "排列" || app.WorkbenchPlaying {
		t.Fatal("switching tools should keep the animation draft and pause playback")
	}
}

func TestWorkbenchRedBlackSampleStartsEditableDraft(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(newOnboardingTestDeps(t, st, "https://api.example.com", "test-key"))
	if err != nil {
		t.Fatal(err)
	}
	app.openWorkbench()
	tt := newFastTester(app.RootView, 360, 720)
	settleAudit(tt)
	if tt.HasText("作品") || !tt.HasText("看样片") {
		t.Fatal("home should group the sample under animation without a header library button")
	}
	if err := tt.Click("红黑树样片"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if err := tt.Click("试做插入动画"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if app.workbenchMode != workbenchAnimation || app.WorkbenchDraft != redBlackSamplePrompt || app.WorkbenchBusy {
		t.Fatal("sample should open an editable draft without submitting it")
	}
}

func TestWorkbenchLandscapePresentationEndsCleanly(t *testing.T) {
	a := &App{WorkbenchOpen: true, workbenchMode: workbenchRedBlack}
	if a.workbenchWantsLandscape() {
		t.Fatal("opening the sample must respect the system orientation")
	}
	a.workbenchMode = workbenchAnimation
	a.toggleWorkbenchPlayback()
	if !a.WorkbenchPlaying || a.workbenchWantsLandscape() {
		t.Fatal("starting playback must not force landscape")
	}
	a.WorkbenchFull = true
	if !a.workbenchWantsLandscape() {
		t.Fatal("the explicit presentation action must request landscape")
	}
	a.exitWorkbenchPresentation()
	if a.WorkbenchPlaying || a.workbenchWantsLandscape() {
		t.Fatal("exiting should pause and return to the system orientation")
	}
}

func TestWorkbenchReviseShowsADifferentVase(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mock := service.NewMockVisualService()
	mock.Delay = 0
	deps := newOnboardingTestDeps(t, st, "https://api.deepseek.com", "sk-test")
	deps.Visual = mock
	app, err := NewApp(deps)
	if err != nil {
		t.Fatal(err)
	}
	app.openWorkbench()
	app.WorkbenchDraft = "画一个蓝色花瓶，插着郁金香"
	app.submitWorkbench()
	waitWorkbench(t, app)

	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)
	if !tt.HasText("钴蓝花瓶，三朵郁金香") {
		t.Fatalf("first vase missing, texts=%v", tt.Texts())
	}

	app.WorkbenchDraft = "换成琥珀色，画五朵"
	app.submitWorkbench()
	waitWorkbench(t, app)
	settleAudit(tt)
	if !tt.HasText("琥珀花瓶，五朵郁金香") || !tt.HasText("第2版") {
		t.Fatalf("revised vase missing, texts=%v", tt.Texts())
	}
	if err := tt.Click("第1版"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("钴蓝花瓶，三朵郁金香") {
		t.Fatalf("rollback should show the first vase, texts=%v", tt.Texts())
	}
}

func TestWorkbenchLessonSteps(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	mock := service.NewMockVisualService()
	mock.Delay = 0
	deps := newOnboardingTestDeps(t, st, "https://api.deepseek.com", "sk-test")
	deps.Visual = mock
	app, err := NewApp(deps)
	if err != nil {
		t.Fatal(err)
	}
	app.openWorkbench()
	app.WorkbenchDraft = "演示一下全排列"
	app.submitWorkbench()
	waitWorkbench(t, app)

	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)
	if !tt.HasText("从空序列开始，三个都还在旁边") {
		t.Fatalf("first step missing, texts=%v", tt.Texts())
	}
	if err := tt.Click("下一步"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("先拿走 1") {
		t.Fatalf("next step missing, texts=%v", tt.Texts())
	}
	if err := tt.Click("播放"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !app.WorkbenchPlaying {
		t.Fatal("play should start")
	}
}

func TestWorkbenchManimMissingStillShowsLesson(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	deps := newOnboardingTestDeps(t, st, "https://api.deepseek.com", "sk-test")
	deps.Manim = service.NewManimService(t.TempDir(), filepath.Join(t.TempDir(), "missing-manim"))
	if deps.Manim == nil {
		t.Skip("desktop renderer only")
	}
	visual := service.NewMockVisualService()
	visual.Delay = 0
	deps.Visual = visual
	app, err := NewApp(deps)
	if err != nil {
		t.Fatal(err)
	}
	app.openWorkbench()
	app.WorkbenchDraft = "全排列"
	app.submitWorkbench()
	waitWorkbench(t, app)
	tt := newFastTester(app.RootView, 412, 892)
	settleAudit(tt)
	if err := tt.Click("播放视频"); err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(2 * time.Second); app.manimVideo.note == "" && time.Now().Before(end); {
		app.FlushPending()
		time.Sleep(5 * time.Millisecond)
	}
	settleAudit(tt)
	if !tt.HasText("没找到 Manim。请先安装，或配置 NEROMANCER_MANIM。") {
		t.Fatalf("expected video setup hint, got %v", tt.Texts())
	}
	if err := tt.Click("编辑动画"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("从空序列开始，三个都还在旁边") {
		t.Fatal("preview must still work when export is unavailable")
	}
}

func waitWorkbench(t *testing.T, app *App) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		app.FlushPending()
		if !app.WorkbenchBusy {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("workbench still drawing")
}
