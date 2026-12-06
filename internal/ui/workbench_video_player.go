package ui

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/workbenchweb"
)

func (a *App) releaseWorkbenchVideo() {
	if a.workbenchReleaseClip != nil {
		a.workbenchReleaseClip()
		a.workbenchReleaseClip = nil
	}
	a.workbenchClip = ""
}

func (a *App) attachWorkbenchVideo(path string) {
	a.releaseWorkbenchVideo()
	a.workbenchClip, a.workbenchReleaseClip = workbenchweb.RegisterClip(path)
	a.openWorkbenchWeb()
}

func (a *App) openWorkbenchHistoryClip(art domain.VisualArtifact, look domain.VisualVersion) {
	if a.WorkbenchArtifact.ID != art.ID || a.WorkbenchArtifact.Current != art.Current {
		a.showWorkbenchArtifact(art)
	}
	if a.Deps.Manim == nil {
		return
	}
	a.selectWorkbenchMode(workbenchSavedVideo)
	s := &a.manimVideo
	if s.artifactID == art.ID && s.version == look.Number {
		if s.path != "" {
			a.attachWorkbenchVideo(s.path)
			return
		}
		if s.stop != nil {
			return
		}
	}
	s.cancelRender()
	a.startManimRender(art, look)
}

func (a *App) exitWorkbenchVideo() {
	wasSaved := a.workbenchMode == workbenchSavedVideo
	a.selectWorkbenchMode(workbenchAnimation)
	if wasSaved {
		a.newWorkbenchAnimation()
	}
}

func (a *App) renderWorkbenchVideoPlayer(c *ui.Context, pal SurfacePalette, top, right, bottom, left float32) {
	mode := a.workbenchMode
	title := "红黑树样片"
	if mode == workbenchBezier {
		title = "贝塞尔曲线"
	} else if mode == workbenchSavedVideo {
		title = workbenchArtifactTitle(a.WorkbenchArtifact)
	}
	ui.Column(c).Fill().Padding(top, right, bottom, left).Children(func() {
		ui.Row(c).FillWidth().Padding(6, 16).Gap(8).AlignItems(ui.Center).Children(func() {
			if workbenchTextButton(c, "wb_exit_video", "返回动画", false, pal).Clicked() {
				a.exitWorkbenchVideo()
			}
			ui.Text(c, title).FontSize(FontTitle).Bold().TextColor(pal.Ink).Grow(1).MinWidth(0).SingleLine()
			if handheldWorkbench() && (mode != workbenchSavedVideo || a.workbenchClip != "") {
				label := "横屏"
				if a.WorkbenchFull {
					label = "退出横屏"
				}
				if workbenchTextButton(c, "wb_rotate_video", label, false, pal).Clicked() {
					a.setWorkbenchVideoLandscape(!a.WorkbenchFull, c.Now())
				}
			}
		})
		if a.workbenchMode != mode {
			return
		}
		if mode == workbenchSavedVideo && a.workbenchClip == "" {
			a.renderWorkbenchVideoProgress(c, pal)
		} else {
			a.renderWorkbenchWebPane(c, pal)
		}
		ui.Row(c).FillWidth().Wrap().Padding(6, 16).Gap(8).Justify(ui.End).Children(func() {
			if mode == workbenchSavedVideo {
				if workbenchTextButton(c, "wb_edit_video", "编辑动画", false, pal).Clicked() {
					a.selectWorkbenchMode(workbenchAnimation)
				}
				if a.workbenchClip != "" && workbenchTextButton(c, "wb_save_clip", "导出 MP4", true, pal).Clicked() {
					a.exportWorkbenchVideo(a.manimVideo.path, a.WorkbenchArtifact.Current)
				}
				return
			}
			label, prompt := "试做插入动画", redBlackSamplePrompt
			if mode == workbenchBezier {
				label, prompt = "用这题做动画", "用分步动画讲解三次贝塞尔曲线：标出 P0、P1、P2、P3，用线段和小球展示同一个 t 怎样逐层插值，最后说明移动中间控制点时两个端点不变。"
			}
			if workbenchTextButton(c, "wb_try_sample", label, true, pal).Disabled(a.WorkbenchBusy).Clicked() {
				a.selectWorkbenchMode(workbenchAnimation)
				a.newWorkbenchAnimation()
				a.WorkbenchDraft = prompt
			}
		})
	})
}

func (a *App) renderWorkbenchVideoProgress(c *ui.Context, pal SurfacePalette) {
	ui.Column(c).FillWidth().Grow(1).Center().Gap(10).Children(func() {
		s := &a.manimVideo
		if s.stop != nil {
			a.renderWorkbenchMessage(c, pal, "正在制作视频…", "做好后会留在这条历史动画里。")
			if workbenchTextButton(c, "wb_stop_clip", "停止", false, pal).Clicked() {
				s.cancelRender()
			}
			return
		}
		note := s.note
		if note == "" {
			note = "可以重试，或先编辑并预览动画。"
		}
		a.renderWorkbenchMessage(c, pal, "视频还没做好", note)
		if look, ok := a.WorkbenchArtifact.CurrentVersion(); ok && workbenchTextButton(c, "wb_retry_clip", "制作视频", true, pal).Clicked() {
			a.startManimRender(a.WorkbenchArtifact, look)
		}
	})
}

func (a *App) setWorkbenchVideoLandscape(landscape bool, now time.Time) {
	a.WorkbenchFull = landscape
	// Remove the embedded native surface while Android resizes the window.
	a.closeWorkbenchWeb()
	a.workbenchWebReopenAt = now.Add(450 * time.Millisecond)
}
