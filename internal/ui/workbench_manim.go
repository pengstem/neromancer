package ui

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

type manimVideoState struct {
	artifactID string
	version    int
	path       string
	note       string
	stop       context.CancelFunc
	generation int
}

func (s *manimVideoState) cancelRender() {
	if s.stop != nil {
		s.stop()
		s.stop = nil
		s.generation++
		s.note = "已停止渲染"
	}
}

func (a *App) renderManimVideo(c *ui.Context, pal SurfacePalette) {
	art := a.WorkbenchArtifact
	version, ok := art.CurrentVersion()
	if !ok || version.StepCount() == 0 || a.WorkbenchBusy || a.Deps.Manim == nil {
		return
	}
	ui.Row(c).FillWidth().Padding(6, 16, 0, 16).Children(func() {
		if workbenchTextButton(c, "wb_manim_play", "播放视频", false, pal).Clicked() {
			a.openWorkbenchHistoryClip(art, version)
		}
	})
}

func (a *App) exportWorkbenchVideo(path string, version int) {
	name := "讲解动画-第" + itoaSmall(version) + "版.mp4"
	a.RunAsync("导出视频", func(context.Context) error {
		_, err := mygo.Dialog.SaveCopy(path, name)
		return err
	})
}

func (a *App) startManimRender(art domain.VisualArtifact, version domain.VisualVersion) {
	s := &a.manimVideo
	if a.Deps.Manim == nil || s.stop != nil {
		return
	}
	gen := s.generation + 1
	*s = manimVideoState{artifactID: art.ID, version: version.Number, generation: gen}
	a.pauseWorkbench()
	var path string
	s.stop = a.runTaskAsync(2*time.Minute, func(ctx context.Context) (err error) {
		path, err = a.Deps.Manim.Render(ctx, art.Title, version)
		if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, service.ErrManimMissing) {
			log.Printf("Manim render: %v", err)
		}
		return err
	}, func(err error) {
		if a.manimVideo.generation != gen {
			return
		}
		a.manimVideo.stop = nil
		switch {
		case err == nil:
			a.manimVideo.path = path
			if a.WorkbenchOpen && a.workbenchMode == workbenchSavedVideo &&
				a.WorkbenchArtifact.ID == art.ID && a.WorkbenchArtifact.Current == version.Number {
				a.attachWorkbenchVideo(path)
			}
		case errors.Is(err, service.ErrManimMissing):
			a.manimVideo.note = "没找到 Manim。请先安装，或配置 NEROMANCER_MANIM。"
		case errors.Is(err, service.ErrManimLesson):
			a.manimVideo.note = service.ErrManimLesson.Error()
		case errors.Is(err, context.DeadlineExceeded):
			a.manimVideo.note = "渲染超时，可以再试一次。"
		default:
			a.manimVideo.note = "没渲染出来，仍可在工作台播放。"
		}
	})
}
