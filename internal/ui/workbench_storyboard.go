package ui

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
)

func (a *App) renderStoryboard(c *ui.Context, pal SurfacePalette, story *domain.Storyboard) {
	i := min(len(story.Frames)-1, max(0, a.WorkbenchFrame))
	frame := story.Frames[i]
	var previous []domain.StoryItem
	blend := float32(1)
	if i > 0 && a.WorkbenchPlaying && a.workbenchMotion && !c.Preferences().ReduceMotion {
		t := clamp01f(float32(c.Now().Sub(a.workbenchTick)) / float32(domain.StoryboardTransition))
		if t < 1 {
			previous = story.Frames[i-1].Items
			blend = t * t * (3 - 2*t)
		}
	}
	zoom, panX, panY := a.WorkbenchZoom, a.WorkbenchPanX, a.WorkbenchPanY
	ui.Column(c).Key("workbench_storyboard").Fill().Padding(14).Gap(8).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, story.Title).FontSize(FontBody).Bold().TextColor(pal.Ink).Grow(1).MinWidth(0).SingleLine()
			ui.Textf(c, "%d / %d", i+1, len(story.Frames)).FontSize(FontMeta).TextColor(pal.InkSecondary).Shrink(0)
		})
		ui.Box(c).Key("storyboard_canvas").Grow(1).MinHeight(0).FillWidth().Clip().Radius(12).Background(pal.Card).
			Role(ui.RoleImage).Label(storyboardImageLabel(frame)).Draw(func(p *ui.Painter, r ui.Rect) {
			baseScale := min(r.W/domain.StoryboardWidth, r.H/domain.StoryboardHeight)
			if baseScale <= 0 {
				return
			}
			scale := baseScale * zoom
			originX := r.X + (r.W-domain.StoryboardWidth*scale)/2 + panX
			originY := r.Y + (r.H-domain.StoryboardHeight*scale)/2 + panY
			drawStoryboard(p, pal, originX, originY, scale, previous, frame.Items, blend)
		})
		ui.Text(c, frame.Caption).FillWidth().FontSize(FontBody).LineHeight(1.35).TextColor(pal.Ink)
	})
}

func storyboardImageLabel(f domain.StoryboardFrame) string {
	var names []string
	for _, item := range f.Items {
		if label := strings.TrimSpace(item.Text); label != "" {
			names = append(names, label)
		}
	}
	if len(names) == 0 {
		return "当前画面"
	}
	return "画面：" + strings.Join(names, "、")
}

func drawStoryboard(p *ui.Painter, pal SurfacePalette, x, y, scale float32, from, to []domain.StoryItem, blend float32) {
	old := make(map[string]domain.StoryItem, len(from))
	if blend < 1 {
		visible := make(map[string]bool, len(to))
		for _, item := range to {
			visible[item.ID] = true
		}
		for _, item := range from {
			if visible[item.ID] {
				old[item.ID] = item
			} else {
				drawStoryItem(p, pal, x, y, scale, item, item, 1, 1-blend)
			}
		}
	}
	for _, item := range to {
		if prev, ok := old[item.ID]; ok {
			drawStoryItem(p, pal, x, y, scale, prev, item, blend, 1)
		} else {
			drawStoryItem(p, pal, x, y, scale, item, item, 1, blend)
		}
	}
}

func drawStoryItem(p *ui.Painter, pal SurfacePalette, x, y, scale float32, from, to domain.StoryItem, blend, alpha float32) {
	if alpha <= 0 {
		return
	}
	lerp := func(a, b int) float32 { return (float32(a) + float32(b-a)*blend) * scale }
	cx, cy := x+lerp(from.X, to.X), y+lerp(from.Y, to.Y)
	color := storyColor(pal, from.Color).Mix(storyColor(pal, to.Color), blend)
	if to.Kind == domain.StoryArrow {
		drawStoryArrow(p, cx, cy, x+lerp(from.ToX, to.ToX), y+lerp(from.ToY, to.ToY), scale, color.Alpha(alpha))
		return
	}
	w, h := lerp(from.W, to.W), lerp(from.H, to.H)
	r := ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}
	if to.Kind == domain.StoryGrid {
		drawStoryGrid(p, r, from, to, pal.Border, color, blend, alpha)
		return
	}
	if to.Kind != domain.StoryText {
		radius := min(w, h) * 0.12
		if to.Kind == domain.StoryCircle {
			radius = min(w, h) / 2
		}
		p.Fill(r, color.Alpha(alpha), radius)
		color = ui.Hex("#fffdf7")
	}
	label := to.Text
	if from.Text != to.Text {
		if blend < 0.5 {
			label, alpha = from.Text, alpha*(1-2*blend)
		} else {
			alpha *= 2*blend - 1
		}
	}
	drawStoryLabel(p, r, label, scale, color.Alpha(alpha))
}

func storyColor(pal SurfacePalette, c domain.StoryColor) ui.Color {
	if hex := c.Hex(); hex != "" {
		return ui.Hex(hex)
	}
	return pal.Ink
}

func drawStoryLabel(p *ui.Painter, r ui.Rect, text string, scale float32, color ui.Color) {
	if text == "" || r.W <= 0 || r.H <= 0 {
		return
	}
	font := ui.Font{Size: min(5.5*scale, r.H*0.65), Weight: 600}
	layout := ui.ShapeText(text, font, 0)
	w, h := layout.Size()
	if w > r.W*0.82 || h > r.H*0.92 {
		font.Size *= min(r.W*0.82/w, r.H*0.92/h)
		layout = ui.ShapeText(text, font, 0)
		w, h = layout.Size()
	}
	p.TextLayout(layout, r.X+(r.W-w)/2, r.Y+(r.H-h)/2, color)
}

func drawStoryArrow(p *ui.Painter, x, y, tx, ty, scale float32, color ui.Color) {
	dx, dy := tx-x, ty-y
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length < 0.1 {
		return
	}
	ux, uy := dx/length, dy/length
	head := min(3*scale, length*0.36)
	bx, by := tx-head*ux, ty-head*uy
	half := head * 0.53
	p.StrokePolyline([][2]float32{{x, y}, {bx, by}}, max(1.3, 0.65*scale), color)
	var tip ui.Path
	tip.MoveTo(tx, ty).LineTo(bx-half*uy, by+half*ux).LineTo(bx+half*uy, by-half*ux).Close()
	p.FillPath(&tip, color)
}

func drawStoryGrid(p *ui.Painter, r ui.Rect, from, to domain.StoryItem, empty, full ui.Color, blend, alpha float32) {
	rows, cols := to.Rows, to.Cols
	if rows < 1 || rows > 8 || cols < 1 || cols > 8 {
		return
	}
	var before, after [64]float32
	for _, i := range from.Lit {
		if i >= 0 && i < len(before) {
			before[i] = 1
		}
	}
	for _, i := range to.Lit {
		if i >= 0 && i < len(after) {
			after[i] = 1
		}
	}
	cw, ch := r.W/float32(cols), r.H/float32(rows)
	gap := min(cw, ch) * 0.10
	for i := 0; i < rows*cols; i++ {
		level := before[i] + (after[i]-before[i])*blend
		cell := ui.Rect{X: r.X + float32(i%cols)*cw + gap/2, Y: r.Y + float32(i/cols)*ch + gap/2, W: cw - gap, H: ch - gap}
		p.Fill(cell, empty.Mix(full, level).Alpha(alpha), gap/2)
	}
}
