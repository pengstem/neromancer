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
	if !ok || version.Kind != domain.VisualLesson || a.WorkbenchBusy {
		return
	}
	s := &a.manimVideo
	matching := s.artifactID == art.ID && s.version == version.Number
	ui.Column(c).FillWidth().Padding(6, 16, 0, 16).Gap(4).Children(func() {
		if a.Deps.Manim == nil {
			ui.Text(c, "手机端可逐步看，渲染视频请用桌面版。").FontSize(FontMeta).TextColor(pal.InkSecondary)
			return
		}
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			switch {
			case s.stop != nil:
				ui.Text(c, "Manim 正在渲染…").FontSize(FontMeta).TextColor(pal.InkSecondary)
				if workbenchTextButton(c, "wb_manim_cancel", "停止", false, pal).Clicked() {
					s.cancelRender()
				}
			case matching && s.path != "":
				path := s.path
				if workbenchTextButton(c, "wb_manim_play", "播放视频", true, pal).Clicked() {
					a.RunAsync("打开视频", func(context.Context) error { return mygo.Shell.OpenPath(path) })
				}
				if workbenchTextButton(c, "wb_manim_export", "导出 MP4", false, pal).Clicked() {
					name := "讲解动画-第" + itoaSmall(version.Number) + "版.mp4"
					a.RunAsync("导出视频", func(context.Context) error {
						_, err := mygo.Dialog.SaveCopy(path, name)
						return err
					})
				}
			default:
				if workbenchTextButton(c, "wb_manim_render", "渲染视频", true, pal).Clicked() {
					a.startManimRender(art, version)
				}
			}
		})
		if matching && s.note != "" {
			ui.Text(c, s.note).FontSize(FontMeta).TextColor(pal.InkSecondary)
		}
	})
}

func (a *App) startManimRender(art domain.VisualArtifact, version domain.VisualVersion) {
	s := &a.manimVideo
	if a.Deps.Manim == nil || s.stop != nil {
		return
	}
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Minute)
	gen := s.generation + 1
	*s = manimVideoState{artifactID: art.ID, version: version.Number, generation: gen, stop: stop}
	a.WorkbenchPlaying = false
	go func() {
		defer stop()
		path, err := a.Deps.Manim.Render(ctx, art.Title, version)
		if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, service.ErrManimMissing) {
			log.Printf("Manim render: %v", err)
		}
		a.Dispatch(func() {
			if a.manimVideo.generation != gen {
				return
			}
			a.manimVideo.stop = nil
			switch {
			case err == nil:
				a.manimVideo.path = path
			case errors.Is(err, service.ErrManimMissing):
				a.manimVideo.note = "没找到 Manim。请先安装，或配置 NEROMANCER_MANIM。"
			case errors.Is(err, service.ErrManimLesson):
				a.manimVideo.note = service.ErrManimLesson.Error()
			case errors.Is(err, context.DeadlineExceeded):
				a.manimVideo.note = "渲染超时，可以再试一次。"
			default:
				a.manimVideo.note = "没渲染出来，仍可逐步看样稿。"
			}
		})
	}()
}
