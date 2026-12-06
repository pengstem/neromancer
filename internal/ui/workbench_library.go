package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

func (a *App) toggleWorkbenchLibrary() {
	if a.workbenchLibraryOpen {
		a.closeWorkbenchLibrary()
		return
	}
	a.pauseWorkbench()
	a.workbenchLibraryOpen = true
	if a.Deps.Visual == nil {
		a.workbenchLibraryNote = service.ErrVisualNotReady.Error()
		return
	}
	arts, err := a.Deps.Visual.List()
	if err != nil {
		a.workbenchLibraryNote = "没能打开作品列表，再点一次试试。"
		return
	}
	a.workbenchLibrary = arts
}

func (a *App) closeWorkbenchLibrary() {
	a.workbenchLibraryOpen = false
	a.workbenchLibrary = nil
	a.workbenchLibraryNote = ""
}

func (a *App) renderWorkbenchLibrary(c *ui.Context, pal SurfacePalette, bottom float32) {
	ui.Scroll(c).Key("workbench_library").Grow(1).AlignSelf(ui.Stretch).MinHeight(0).Margin(12, 16, 16+bottom, 16).
		Radius(18).Clip().Background(pal.SoftPanel).Border(1, pal.Border).Children(func() {
		ui.Column(c).FillWidth().Padding(14).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "历史动画").FontSize(FontTitle).Bold().TextColor(pal.Ink).Grow(1)
				if workbenchTextButton(c, "wb_history_back", "返回动画", false, pal).Clicked() {
					a.closeWorkbenchLibrary()
				}
			})
			if a.workbenchLibraryNote != "" {
				ui.Text(c, a.workbenchLibraryNote).TextColor(pal.InkSecondary)
			} else if len(a.workbenchLibrary) == 0 {
				ui.Text(c, "还没做过动画。返回就能开始做。").TextColor(pal.InkSecondary)
			}
			for _, art := range a.workbenchLibrary {
				title := workbenchArtifactTitle(art)
				row := ui.ButtonBase(c).Key("wb_art_"+art.ID).Label("打开 "+title).FillWidth().
					Background(pal.Card).Border(1, pal.Border).Radius(12).Padding(10, 12).Cursor(ui.CursorPointer)
				row.Children(func() {
					ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Text(c, title).FontSize(FontBody).TextColor(pal.Ink).SingleLine().Grow(1).MinWidth(0)
						ui.Textf(c, "%d 版", len(art.Versions)).FontSize(FontMeta).TextColor(pal.InkSecondary).Shrink(0)
					})
				})
				if row.Clicked() {
					a.manimVideo.cancelRender()
					a.showWorkbenchArtifact(art)
					a.closeWorkbenchLibrary()
					break
				}
			}
		})
	})
}

func workbenchArtifactTitle(art domain.VisualArtifact) string {
	if current, ok := art.CurrentVersion(); ok && current.Storyboard != nil {
		return current.Storyboard.Title
	}
	return art.Title
}
