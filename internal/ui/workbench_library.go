package ui

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

func (a *App) refreshWorkbenchHistory() {
	if a.Deps.Visual == nil {
		return
	}
	if works, err := a.Deps.Visual.List(); err == nil {
		a.workbenchLibrary = service.AnimationLibrary(works)
	}
}

func (a *App) renderWorkbenchHistory(c *ui.Context, pal SurfacePalette) {
	if len(a.workbenchLibrary) == 0 {
		return
	}
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Text(c, "历史动画").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
		for _, art := range a.workbenchLibrary {
			look, _ := art.CurrentVersion()
			title := workbenchArtifactTitle(art)
			detail := fmt.Sprintf("%d 步 · 第 %d 版", look.StepCount(), art.Current)
			if workbenchClipRow(c, pal, "wb_art_"+art.ID, "打开 "+title, title, detail, func() {
				if look.Storyboard == nil || len(look.Storyboard.Frames) == 0 {
					ui.Box(c).Size(96, 54).Radius(8).Shrink(0).Background(pal.SoftPanel).Center().Children(func() {
						ui.Icon(c, IconFilmstrip).Size(22, 22).TextColor(pal.InkSecondary)
					})
					return
				}
				items := look.Storyboard.Frames[0].Items
				ui.Box(c).Size(96, 54).Radius(8).Shrink(0).Clip().Background(pal.SoftPanel).Draw(func(p *ui.Painter, r ui.Rect) {
					scale := min(r.W/domain.StoryboardWidth, r.H/domain.StoryboardHeight)
					drawStoryboard(p, pal, r.X+(r.W-domain.StoryboardWidth*scale)/2,
						r.Y+(r.H-domain.StoryboardHeight*scale)/2, scale, nil, items, 1)
				})
			}) {
				a.openWorkbenchHistoryClip(art, look)
				break
			}
		}
	})
}

func workbenchArtifactTitle(art domain.VisualArtifact) string {
	if current, ok := art.CurrentVersion(); ok && current.Storyboard != nil {
		return current.Storyboard.Title
	}
	return art.Title
}
