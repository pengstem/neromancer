package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/workbenchweb"
)

var redBlackCover, _ = ui.DecodeBitmap(workbenchweb.RedBlackCover())

func (a *App) renderWorkbenchHome(c *ui.Context, pal SurfacePalette, bottom float32) {
	ui.Scroll(c).Key("workbench_animation_home").FillWidth().Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().Padding(14, 16, 12+bottom, 16).Gap(14).Children(func() {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, "做动画").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
				a.renderWorkbenchComposer(c, pal)
			})
			if !a.WorkbenchBusy {
				ui.Column(c).FillWidth().Gap(6).Children(func() {
					ui.Text(c, "看样片").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
					a.renderRedBlackSampleCard(c, pal)
				})
				if a.workbenchHasHistory && workbenchTextButton(c, "wb_history", "历史动画", false, pal).Clicked() {
					a.toggleWorkbenchLibrary()
				}
			}
		})
	})
}

func (a *App) renderRedBlackSampleCard(c *ui.Context, pal SurfacePalette) {
	card := ui.ButtonBase(c).Key("wb_red_black_sample").Label("红黑树样片").FillWidth().Padding(10, 12).
		Radius(RadiusCard).Background(pal.Card).Border(1, pal.Border).Cursor(ui.CursorPointer)
	card.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			if redBlackCover != nil {
				ui.Image(c, redBlackCover).Size(96, 54).Fit(ui.Contain).Radius(8).Clip().Shrink(0)
			}
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, "红黑树样片").FontSize(FontCardTitle).Bold().TextColor(pal.Ink).SingleLine()
				ui.Text(c, "插入、删除、左旋 · 22 秒").FontSize(FontCaption).TextColor(pal.InkSecondary).SingleLine()
			})
			ui.Icon(c, IconChevronRight).Size(16, 16).TextColor(pal.InkSecondary).Shrink(0)
		})
	})
	if card.Clicked() {
		a.selectWorkbenchMode(workbenchRedBlack)
	}
}
