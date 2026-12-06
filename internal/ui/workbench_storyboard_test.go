package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	myui "github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

func TestWorkbenchGeneratesPlaysAndReopensStoryboard(t *testing.T) {
	data, err := os.ReadFile("../testdata/storyboard.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected animation request: %s %s", r.Method, r.URL)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
			"finish_reason": "stop",
			"message":       map[string]string{"content": string(data)},
		}}})
	}))
	defer server.Close()
	vaultPath := filepath.Join(t.TempDir(), "vault.json")
	st, err := store.Open(vaultPath)
	if err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(newOnboardingTestDeps(t, st, server.URL, "key-for-test"))
	if err != nil {
		t.Fatal(err)
	}
	app.openWorkbench()
	tt := myui.NewTester(app.RootView, 412, 892)
	settleAudit(tt)
	app.WorkbenchDraft = "用两个小球讲清怎么从大到小交换位置"
	if err := tt.Click("生成动画"); err != nil {
		t.Fatal(err)
	}
	waitWorkbench(t, app)
	settleAudit(tt)
	if !tt.HasText("让两个数排好队") || !tt.HasText("先比较两个数。") || !tt.HasText("1 / 3") {
		t.Fatalf("first generated frame missing: %v", tt.Texts())
	}
	id := app.WorkbenchArtifact.ID
	if id == "" {
		t.Fatal("animation was not saved")
	}

	if err := tt.Click("播放"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(950 * time.Millisecond)
	if app.WorkbenchFrame != 0 {
		t.Fatal("preview ignored the first frame's hold time")
	}
	tt.Advance(200 * time.Millisecond)
	if app.WorkbenchFrame != 1 || !app.workbenchMotion {
		t.Fatal("preview did not advance and animate to the next frame")
	}
	tt.Advance(200 * time.Millisecond)
	if err := tt.Click("暂停"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("大的往右走，小的往左走。") || !tt.HasText("2 / 3") {
		t.Fatalf("second generated frame missing: %v", tt.Texts())
	}
	maybeSaveAuditPNG(t, resolveVisualAuditDir(), tt, "workbench-generated-animation.png")
	if err := tt.Click("下一步"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !tt.HasText("两个数已经排好。") || app.WorkbenchPlaying {
		t.Fatal("manual stepping should show the last frame without restarting playback")
	}
	if err := tt.Click("新动画"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if app.WorkbenchArtifact.ID != "" || !tt.HasText("生成动画") {
		t.Fatal("starting a new animation should not edit the old one")
	}
	if err := tt.Click("历史动画"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if err := tt.Click("打开 让两个数排好队"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if app.WorkbenchArtifact.ID != id || !tt.HasText("先比较两个数。") {
		t.Fatal("the previous work is not accessible from the library")
	}

	// Open a fresh app/store without credentials: saved frames are still playable.
	reopened, err := store.Open(vaultPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.SetSetting(settingDeepSeekOnboardingSeen, "1"); err != nil {
		t.Fatal(err)
	}
	fresh, err := NewApp(newOnboardingTestDeps(t, reopened, server.URL, ""))
	if err != nil {
		t.Fatal(err)
	}
	fresh.openWorkbench()
	freshUI := newFastTester(fresh.RootView, 412, 892)
	settleAudit(freshUI)
	if err := freshUI.Click("历史动画"); err != nil {
		t.Fatal(err)
	}
	settleAudit(freshUI)
	if err := freshUI.Click("打开 让两个数排好队"); err != nil {
		t.Fatal(err)
	}
	settleAudit(freshUI)
	if fresh.WorkbenchArtifact.ID != id || fresh.WorkbenchStatus != domain.VisualReady {
		t.Fatal("relaunch did not expose the saved animation offline")
	}
}

func TestWorkbenchStoryboardMissingKeyOffersSettingsAndSample(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetSetting(settingDeepSeekOnboardingSeen, "1"); err != nil {
		t.Fatal(err)
	}
	app, err := NewApp(newOnboardingTestDeps(t, st, "https://api.example.com", ""))
	if err != nil {
		t.Fatal(err)
	}
	app.openWorkbench()
	app.WorkbenchDraft = "用三个圆演示交集"
	tt := newFastTester(app.RootView, 360, 720)
	settleAudit(tt)
	if err := tt.Click("生成动画"); err != nil {
		t.Fatal(err)
	}
	waitWorkbench(t, app)
	settleAudit(tt)
	if app.WorkbenchDraft != "用三个圆演示交集" || app.WorkbenchArtifact.ID != "" || !tt.HasText("去 DeepSeek 设置") {
		t.Fatalf("missing key should keep the draft and offer settings: %v", tt.Texts())
	}
	if err := tt.Click("去 DeepSeek 设置"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if !app.SettingsModalOpen || !tt.HasText("DeepSeek 设置") {
		t.Fatal("settings button did not open the existing configuration sheet")
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	settleAudit(tt)
	if app.SettingsModalOpen {
		t.Fatal("settings sheet did not close")
	}
	if err := tt.Click("看样例"); err != nil {
		t.Fatal(err)
	}
	waitWorkbench(t, app)
	settleAudit(tt)
	if !tt.HasText("从空序列开始，三个都还在旁边") || app.WorkbenchArtifact.ID == "" {
		t.Fatalf("offline sample did not open: %v", tt.Texts())
	}
}
