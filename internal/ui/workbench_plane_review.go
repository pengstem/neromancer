package ui

import (
	"fmt"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

func (a *App) renderPlaneReview(c *ui.Context, pal SurfacePalette) {
	s := &a.planeReview
	switch s.panel {
	case planeReviewEdit:
		a.renderPlaneHandoff(c, pal)
		return
	case planeReviewNotes:
		a.renderPlaneNotes(c, pal)
		return
	}
	a.renderPlaneComposer(c, pal, true)
	if s.note != "" {
		ui.Text(c, s.note).Padding(0, 16, 6, 16).FontSize(FontMeta).TextColor(pal.InkSecondary)
	}
	disabled := a.workbenchWeb == nil || s.busy || a.planeDiagram.stop != nil
	ui.Row(c).FillWidth().Padding(0, 16, 10, 16).Gap(8).Children(func() {
		if planeAction(c, pal, "plane_notes", "批注", IconBubble, false, disabled).Clicked() {
			a.openPlanePanel(planeReviewNotes)
		}
		if planeAction(c, pal, "plane_edit", "编辑", IconBench, false, disabled).Clicked() {
			a.openPlanePanel(planeReviewEdit)
		}
		if planeAction(c, pal, "plane_save", "保存", IconDownload, true, disabled).Clicked() {
			a.exportPlane(false, false)
		}
	})
}

func planeAction(c *ui.Context, pal SurfacePalette, key, label string, icon *ui.SVG, primary, disabled bool) ui.Element {
	fg, bg, border := pal.Ink, pal.Card, pal.Border
	if primary {
		fg, bg, border = pal.AccentText, pal.Accent, pal.Accent
	}
	b := ui.ButtonBase(c).Key(key).Label(label).Disabled(disabled).Grow(1).MinWidth(0).Height(44).
		Padding(0, 8).Radius(12).Background(bg).Border(1, border).Center().Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			if icon != nil {
				ui.Icon(c, icon).Size(16, 16).TextColor(fg).Shrink(0)
			}
			ui.Text(c, label).FontSize(FontBody).Bold().TextColor(fg).SingleLine()
		})
	})
	return b
}

func planeReviewCard(c *ui.Context, pal SurfacePalette, key string) ui.Element {
	return ui.Column(c).Key(key).AlignSelf(ui.Stretch).Margin(8, 16, 10, 16).Padding(10, 12, 12, 12).Gap(8).
		Radius(16).Background(pal.Card).Border(1, pal.Border)
}

func (a *App) renderPlaneHandoff(c *ui.Context, pal SurfacePalette) {
	s := &a.planeReview
	planeReviewCard(c, pal, "plane_handoff").Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "把文件发到电脑，在 Excalidraw 网页打开就能改。").Grow(1).MinWidth(0).
				FontSize(FontBody).TextColor(pal.Ink)
			a.renderPlanePanelClose(c)
		})
		a.renderPlaneReviewStatus(c, pal)
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			if planeAction(c, pal, "plane_copy_url", "复制网址", nil, false, s.busy).Clicked() {
				mygo.Clipboard.WriteText(service.PlaneEditorURL)
				s.note = "已复制 excalidraw.com。"
			}
			if planeAction(c, pal, "plane_share", "分享文件", IconShare, true, s.busy).Clicked() {
				a.exportPlane(true, false)
			}
		})
		if len(s.notes) > 0 {
			if workbenchTextButton(c, "plane_share_notes", "连同批注分享", false, pal).Disabled(s.busy).Clicked() {
				a.exportPlane(true, true)
			}
		}
	})
}

func (a *App) renderPlaneNotes(c *ui.Context, pal SurfacePalette) {
	s := &a.planeReview
	planeReviewCard(c, pal, "plane_notes_panel").Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.TextInputBase(c.Key("plane_note_text"), &s.draft).Grow(1).MinWidth(0).Height(44).
				Padding(0, 10).Radius(10).Background(pal.SoftPanel).Border(1, pal.Border).
				Label("批注内容").Placeholder("哪里想留，哪里想改？").PlaceholderColor(pal.InkSecondary).
				FontSize(FontBody).TextColor(pal.Ink).Disabled(s.busy || s.recording)
			a.renderPlanePanelClose(c)
		})
		if len(s.notes) > 0 {
			ui.Scroll(c).Key("plane_note_list").FillWidth().Height(min(124, float32(len(s.notes))*64)).Children(func() {
				ui.Column(c).FillWidth().Gap(5).Children(func() {
					for i := len(s.notes) - 1; i >= 0; i-- {
						a.renderPlaneNote(c, pal, s.notes[i])
					}
				})
			})
		}
		a.renderPlaneReviewStatus(c, pal)
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			if runtime.GOOS == "android" && a.Deps.Media != nil && s.audioPath == "" {
				label, icon := "录音", IconMic
				if s.recording {
					label, icon = "录完并记下", IconStop
				}
				if planeAction(c, pal, "plane_record", label, icon, s.recording, s.busy).Clicked() {
					a.togglePlaneRecording()
				}
			}
			if !s.recording && planeAction(c, pal, "plane_note_commit", "记下", IconCheck, true, s.busy).Clicked() {
				a.savePlaneNote()
			}
		})
	})
}

func (a *App) renderPlaneNote(c *ui.Context, pal SurfacePalette, note domain.PlaneNote) {
	s := &a.planeReview
	ui.Column(c).Key("plane_note_"+note.ID).FillWidth().Padding(5, 9).Gap(4).Radius(8).Background(pal.SoftPanel).Children(func() {
		if note.Text != "" {
			ui.Text(c, note.Text).FontSize(FontBody).TextColor(pal.Ink)
		}
		if note.AudioPath == "" {
			return
		}
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			label := "播放"
			if m := a.Deps.Media; m != nil {
				if _, playing := m.PlaybackProgress(note.AudioPath); playing {
					label = "停止"
				}
			}
			if workbenchTextButton(c, "plane_note_play", label, false, pal).Disabled(s.busy || s.recording).Clicked() {
				a.playPlaneNote(note.AudioPath)
			}
			seconds := (note.DurationMS + 999) / 1000
			ui.Text(c, fmt.Sprintf("%d:%02d", seconds/60, seconds%60)).Grow(1).FontSize(FontMeta).TextColor(pal.InkSecondary)
			if note.Transcript == "" && workbenchTextButton(c, "plane_note_asr", "转文字", false, pal).
				Disabled(s.busy || s.recording).Clicked() {
				a.transcribePlaneNote(note.ID)
			}
		})
		if note.Transcript != "" {
			ui.Text(c, note.Transcript).FontSize(FontBody).TextColor(pal.Ink)
		}
	})
}

func (a *App) renderPlanePanelClose(c *ui.Context) {
	if GhostIconAction(c, "plane_panel_close", IconClose, "返回草图", false).Clicked() {
		a.closePlaneReview()
	}
}

func (a *App) renderPlaneReviewStatus(c *ui.Context, pal SurfacePalette) {
	if a.planeReview.note != "" {
		ui.Text(c, a.planeReview.note).FontSize(FontMeta).TextColor(pal.InkSecondary)
	}
}
