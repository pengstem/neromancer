package ui

import (
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/workbenchweb"
)

var redBlackCover, _ = ui.DecodeBitmap(workbenchweb.SampleCover("red-black-tree"))
var bezierCover, _ = ui.DecodeBitmap(workbenchweb.SampleCover("bezier"))

func (a *App) renderWorkbenchHome(c *ui.Context, pal SurfacePalette, bottom float32) {
	ui.Scroll(c).Key("workbench_animation_home").FillWidth().Grow(1).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().Padding(14, 16, 12+bottom, 16).Gap(14).Children(func() {
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, "做动画").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
				a.renderWorkbenchComposer(c, pal)
			})
			if a.WorkbenchBusy {
				return
			}
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				ui.Text(c, "看样片").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
				for _, sample := range []struct {
					mode               workbenchMode
					key, title, detail string
					cover              *ui.Bitmap
				}{
					{workbenchRedBlack, "wb_red_black_sample", "红黑树样片", "插入、删除、左旋 · 22 秒", redBlackCover},
					{workbenchBezier, "wb_bezier_sample", "贝塞尔曲线", "控制点怎么改变弧线 · 14 秒", bezierCover},
				} {
					if workbenchClipRow(c, pal, sample.key, sample.title, sample.title, sample.detail, func() {
						if sample.cover != nil {
							ui.Image(c, sample.cover).Size(96, 54).Fit(ui.Contain).Radius(8).Clip().Shrink(0)
						}
					}) {
						a.selectWorkbenchMode(sample.mode)
					}
				}
			})
			a.renderWorkbenchHistory(c, pal)
		})
	})
}

func workbenchClipRow(c *ui.Context, pal SurfacePalette, key, label, title, detail string, thumbnail func()) bool {
	card := ui.ButtonBase(c).Key(key).Label(label).FillWidth().Padding(10, 12).
		Radius(RadiusCard).Background(pal.Card).Border(1, pal.Border).Cursor(ui.CursorPointer)
	card.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			thumbnail()
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, title).FontSize(FontCardTitle).Bold().TextColor(pal.Ink).SingleLine()
				ui.Text(c, detail).FontSize(FontCaption).TextColor(pal.InkSecondary).SingleLine()
			})
			ui.Icon(c, IconChevronRight).Size(16, 16).TextColor(pal.InkSecondary).Shrink(0)
		})
	})
	return card.Clicked()
}
