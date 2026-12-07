package ui

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
)

const phonePlaneReview = runtime.GOOS == "android" || runtime.GOOS == "ios"

type planeInsertion struct {
	ID      string         `json:"id"`
	Diagram domain.Diagram `json:"diagram"`
}

type planeDiagramState struct {
	draft, note string
	needsKey    bool
	adding      bool
	generation  int
	stop        context.CancelFunc
	pending     *planeInsertion
}

func (a *App) renderPlaneComposer(c *ui.Context, pal SurfacePalette, review bool) {
	s := &a.planeDiagram
	ui.Column(c).FillWidth().Padding(7, 16, 9, 16).Gap(6).Children(func() {
		if s.adding {
			ui.Text(c, "正在加入画布…").FontSize(FontMeta).TextColor(pal.InkSecondary)
			return
		}
		if s.stop != nil {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "正在画草图…").FontSize(FontMeta).TextColor(pal.InkSecondary).Grow(1)
				if workbenchTextButton(c, "plane_cancel", "取消", false, pal).Clicked() {
					a.cancelPlaneDiagram()
				}
			})
			return
		}
		if s.note != "" {
			ui.Text(c, s.note).FontSize(FontMeta).TextColor(pal.InkSecondary)
		}
		if s.needsKey && workbenchTextButton(c, "plane_settings", "去 DeepSeek 设置", false, pal).Clicked() {
			a.openSettingsPrompt(settingsPromptUnavailable, s.note)
		}
		if s.pending != nil {
			ui.Row(c).FillWidth().Gap(8).Children(func() {
				if workbenchTextButton(c, "plane_retry_insert", "加入画布", true, pal).Clicked() {
					a.applyPlaneDiagram()
				}
				if workbenchTextButton(c, "plane_discard_insert", "放弃草图", false, pal).Clicked() {
					s.pending, s.note = nil, ""
				}
			})
			return
		}
		ui.Row(c).FillWidth().Padding(6, 7, 6, 12).Gap(8).AlignItems(ui.Center).
			Radius(12).Background(pal.Card).Border(1, pal.Border).Children(func() {
			disabled := review && a.planeReview.busy
			field := ui.TextInputBase(c.Key("plane_prompt"), &s.draft).
				Placeholder("例如：画出 BFS 的队列变化").PlaceholderColor(pal.InkSecondary).
				Label("描述你想画的结构").FontSize(FontBody).TextColor(pal.Ink).Grow(1).MinWidth(0).Disabled(disabled)
			clicked := workbenchTextButton(c, "plane_generate", "生成草图", true, pal).Disabled(disabled).Clicked()
			if field.Submitted() || clicked {
				a.submitPlaneDiagram()
			}
		})
		if !review {
			ui.Text(c, "Excalidraw · 草稿存在本机，重要作品请从菜单导出。").FontSize(FontCaption).TextColor(pal.InkSecondary)
		}
	})
}

func (a *App) submitPlaneDiagram() {
	s := &a.planeDiagram
	if s.stop != nil || s.pending != nil || !a.WorkbenchOpen || a.workbenchMode != workbenchPlane {
		return
	}
	s.needsKey = false
	prompt := strings.TrimSpace(s.draft)
	if prompt == "" {
		s.note = "先说一句想画什么。"
		return
	}
	if utf8.RuneCountInString(prompt) > 1200 {
		s.note = "这段描述有点长，先缩到 1200 字以内。"
		return
	}
	if a.workbenchWeb == nil {
		s.note = "先打开画布，再生成草图。"
		return
	}
	s.generation++
	gen := s.generation
	s.note = ""
	var diagram domain.Diagram
	s.stop = a.runTaskAsync(100*time.Second, func(ctx context.Context) (err error) {
		diagram, err = a.Deps.Diagram.Generate(ctx, prompt)
		return err
	}, func(err error) {
		if s.generation != gen {
			return
		}
		s.stop = nil
		if err != nil {
			s.needsKey = ai.IsConfigUnusableError(err)
			switch {
			case errors.Is(err, ai.ErrMissingAPIKey):
				s.note = "先在 DeepSeek 设置里填好 API Key。"
			case s.needsKey:
				s.note = "DeepSeek 暂时不能用，检查一下密钥、额度和模型。"
			case errors.Is(err, ai.ErrDiagramInvalid):
				s.note = ai.ErrDiagramInvalid.Error()
			case errors.Is(err, context.DeadlineExceeded):
				s.note = "等得有点久，稍后再试。"
			default:
				s.note = "这次没画出来，检查网络后再试。"
			}
			return
		}
		s.pending = &planeInsertion{ID: rand.Text(), Diagram: diagram}
		a.applyPlaneDiagram()
	})
}

func (a *App) applyPlaneDiagram() {
	s := &a.planeDiagram
	if s.stop != nil || s.pending == nil || !a.WorkbenchOpen || a.workbenchMode != workbenchPlane {
		return
	}
	if a.workbenchWeb == nil {
		s.note = "草图已经画好。重新打开画布后可以加入。"
		return
	}
	script, err := planeInsertScript(*s.pending)
	if err != nil {
		s.note = "没能把草图加到画布。"
		return
	}
	page := a.workbenchWeb.Page()
	s.generation++
	gen := s.generation
	s.adding = true
	var result any
	s.stop = a.runTaskAsync(15*time.Second, func(ctx context.Context) (err error) {
		if err := ctx.Err(); err != nil {
			return err
		}
		result, err = page.EvalContext(ctx, script)
		return err
	}, func(err error) {
		if s.generation != gen {
			return
		}
		s.stop, s.adding = nil, false
		status, _ := result.(string)
		if err != nil || (status != "ok" && status != "unsaved") {
			s.note = "草图已经画好，等画布打开后再加入。"
			return
		}
		s.pending, s.draft = nil, ""
		if phonePlaneReview {
			s.note = ""
			if status == "unsaved" {
				s.note = "草稿没能自动保存，请点「保存」留一份。"
			}
		} else {
			s.note = "已加到画布，可以继续拖动或改字。"
			if status == "unsaved" {
				s.note = "已加到画布，但草稿没能保存。请从菜单导出。"
			}
		}
	})
}

func (a *App) cancelPlaneDiagram() {
	s := &a.planeDiagram
	if s.stop == nil {
		return
	}
	s.stop()
	s.stop, s.adding = nil, false
	s.generation++
	if s.pending == nil {
		s.note = "已经停了。"
	} else {
		s.note = "草图已经画好，返回后可以加入。"
	}
}

// Marshaling prevents model labels from becoming executable code. Check the
// location inside the same evaluation so a navigated view cannot receive data.
func planeInsertScript(p planeInsertion) (string, error) {
	encoded, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	return planeAppScript(`hash === '' || hash === '#sketch' || hash === '#review'`,
		`window.neroInsertDiagram?.(`+string(encoded)+`) ?? 'not-ready'`), nil
}

func planeAppScript(allowedRoute, expression string) string {
	return `(() => {
	  const { protocol, host, pathname, hash } = location;
	  const app = protocol === 'mygo:' && host === 'localhost' ||
	    (protocol === 'https:' || protocol === 'http:') && host === 'mygo.localhost';
	  if (!app || (pathname !== '/' && pathname !== '/index.html') || !(` + allowedRoute + `)) return null;
	  return ` + expression + `;
	})()`
}
