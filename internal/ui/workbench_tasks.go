package ui

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

func (a *App) openWorkbench() {
	a.closeOrbDials()
	a.closeTimeline()
	a.WorkbenchOpen = true
	if a.workbenchMode != workbenchAnimation && a.workbenchWeb == nil {
		a.openWorkbenchWeb()
	}
	if a.Deps.Visual != nil {
		if arts, err := a.Deps.Visual.List(); err == nil {
			a.workbenchHasHistory = len(arts) != 0
		}
	}
}

func (a *App) closeWorkbench() {
	a.WorkbenchOpen = false
	a.WorkbenchFull = false
	a.pauseWorkbench()
	a.workbenchDrag = false
	a.closeWorkbenchLibrary()
	a.closeWorkbenchWeb()
	if a.workbenchMode == workbenchRedBlack {
		a.workbenchMode = workbenchAnimation
		a.workbenchTab = 1
	}
	a.manimVideo.cancelRender()
	a.cancelWorkbench()
}

func (a *App) pauseWorkbench() {
	a.WorkbenchPlaying = false
	a.workbenchTick = time.Time{}
	a.workbenchMotion = false
}

func (a *App) newWorkbenchAnimation() {
	if a.WorkbenchBusy {
		return
	}
	a.closeWorkbenchLibrary()
	a.manimVideo.cancelRender()
	a.showWorkbenchArtifact(domain.VisualArtifact{})
}

func (a *App) showWorkbenchArtifact(art domain.VisualArtifact) {
	a.WorkbenchArtifact = art
	if art.ID != "" {
		a.workbenchHasHistory = true
	}
	a.WorkbenchStatus = art.Status
	a.WorkbenchFrame = 0
	a.pauseWorkbench()
	a.workbenchDrag = false
	a.WorkbenchZoom = 1
	a.WorkbenchPanX, a.WorkbenchPanY = 0, 0
	a.WorkbenchDraft, a.WorkbenchNote = "", ""
	a.workbenchNeedsSettings = false
}

func (a *App) submitWorkbench() {
	if a.WorkbenchBusy {
		return
	}
	text := strings.TrimSpace(a.WorkbenchDraft)
	if text == "" {
		a.setWorkbenchError(errors.New("先说一句想看的"))
		return
	}
	art := a.WorkbenchArtifact
	a.runWorkbench(func(ctx context.Context) (domain.VisualArtifact, error) {
		if art.ID != "" {
			return a.Deps.Visual.Revise(ctx, art.ID, art.Current, text, service.VisualOptions{})
		}
		return a.Deps.Visual.Generate(ctx, text, service.VisualOptions{})
	})
}

func (a *App) startWorkbenchExample() {
	a.runWorkbench(func(ctx context.Context) (domain.VisualArtifact, error) {
		return a.Deps.Visual.Generate(ctx, "", service.VisualOptions{Example: true})
	})
}

func (a *App) cancelWorkbench() {
	if a.workbenchStop != nil {
		a.workbenchStop()
		a.workbenchStop = nil
		a.workbenchGen++
		a.finishWorkbench(domain.VisualArtifact{}, context.Canceled)
	}
}

func (a *App) useWorkbenchVersion(n int) {
	if a.WorkbenchBusy || a.Deps.Visual == nil || a.WorkbenchArtifact.ID == "" || a.WorkbenchArtifact.Current == n {
		return
	}
	art, err := a.Deps.Visual.UseVersion(a.WorkbenchArtifact.ID, n)
	if err != nil {
		a.setWorkbenchError(err)
		return
	}
	a.manimVideo.cancelRender()
	draft := a.WorkbenchDraft
	a.showWorkbenchArtifact(art)
	a.WorkbenchDraft = draft
}

func (a *App) runWorkbench(work func(context.Context) (domain.VisualArtifact, error)) {
	if a.WorkbenchBusy {
		return
	}
	if a.Deps.Visual == nil {
		a.setWorkbenchError(service.ErrVisualNotReady)
		return
	}
	a.pauseWorkbench()
	a.manimVideo.cancelRender()
	a.workbenchGen++
	gen := a.workbenchGen
	a.WorkbenchBusy = true
	a.WorkbenchStatus = domain.VisualGenerating
	a.WorkbenchNote = ""
	a.workbenchNeedsSettings = false
	var art domain.VisualArtifact
	a.workbenchStop = a.runTaskAsync(100*time.Second, func(ctx context.Context) (err error) {
		art, err = work(ctx)
		return err
	}, func(err error) {
		if a.workbenchGen != gen {
			return
		}
		a.workbenchStop = nil
		a.finishWorkbench(art, err)
	})
}

func (a *App) finishWorkbench(art domain.VisualArtifact, err error) {
	a.WorkbenchBusy = false
	if errors.Is(err, context.Canceled) || errors.Is(err, service.ErrVisualCanceled) || art.Status == domain.VisualCanceled {
		a.WorkbenchStatus = domain.VisualCanceled
		a.WorkbenchNote = "已经停了"
		return
	}
	if err != nil {
		a.setWorkbenchError(err)
		return
	}
	a.showWorkbenchArtifact(art)
}

func (a *App) setWorkbenchError(err error) {
	a.WorkbenchStatus = domain.VisualFailed
	a.workbenchNeedsSettings = ai.IsConfigUnusableError(err)
	var apiErr *ai.APIError
	var urlErr *url.Error
	switch {
	case errors.Is(err, ai.ErrMissingAPIKey):
		a.WorkbenchNote = "先在 DeepSeek 设置里填好 API Key。"
	case a.workbenchNeedsSettings:
		a.WorkbenchNote = "DeepSeek 暂时不能用，检查一下密钥、额度和模型设置。"
	case errors.Is(err, ai.ErrStoryboardInvalid):
		a.WorkbenchNote = ai.ErrStoryboardInvalid.Error()
	case errors.Is(err, service.ErrVisualSave):
		a.WorkbenchNote = service.ErrVisualSave.Error()
	case errors.Is(err, context.DeadlineExceeded):
		a.WorkbenchNote = "等得有点久，这次没生成。可以再试一次。"
	case errors.As(err, &apiErr):
		a.WorkbenchNote = "DeepSeek 没能生成这次的动画，稍后再试。"
		if apiErr.StatusCode == http.StatusTooManyRequests {
			a.WorkbenchNote = "DeepSeek 现在有点忙，稍等一下再试。"
		}
	case errors.As(err, &urlErr):
		a.WorkbenchNote = "没连上 DeepSeek，检查网络后再试。"
	default:
		a.WorkbenchNote = err.Error()
	}
}
