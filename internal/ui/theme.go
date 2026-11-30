// Package ui implements Neromancer's pure-Go GPU-rendered native user interface
// built on github.com/egoist/mygo/ui.
package ui

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
)

// Unified typography scale and corner radius scale.
//
// The "Paper Notebook" direction leans on clear size contrast instead of
// colour: quiet 12px eyebrows, 14px reading text, 16px card titles and a
// 26px greeting so each screen has one obvious place for the eye to land.
const (
	FontCaption   float32 = 11.0
	FontMeta      float32 = 12.0
	FontBody      float32 = 14.0
	FontCardTitle float32 = 16.0
	FontTitle     float32 = 18.0
	FontHero      float32 = 21.0
	FontGreeting  float32 = 26.0
	FontMetric    float32 = 30.0

	RadiusTag     float32 = 6.0
	RadiusControl float32 = 12.0
	RadiusCard    float32 = 20.0
	RadiusPill    float32 = 999.0
)

// Paper Notebook palette tokens: warm paper canvas, near-black ink, and a
// single cinnabar (朱砂) accent. Everything else stays neutral so the user's
// own words carry the colour.
var (
	ColorCanvasBg      = ui.Hex("#F4F1EB")
	ColorCardBg        = ui.Hex("#FFFDF9")
	ColorSoftPanel     = ui.Hex("#F0ECE4")
	ColorSecondaryFill = ui.Hex("#ECE7DE")
	ColorSecondaryHov  = ui.Hex("#E4DED3")
	ColorSecondaryAct  = ui.Hex("#DAD3C6")
	ColorBorderSoft    = ui.Hex("#E6E0D6")
	ColorInkPrimary    = ui.Hex("#1F1D1A")
	ColorInkSecondary  = ui.Hex("#5C5750")
	ColorInkMuted      = ui.Hex("#8E887F")
	ColorBrandAccent   = ui.Hex("#1F1D1A")
	ColorBrandHover    = ui.Hex("#2F2C28")
	ColorBrandPressed  = ui.Hex("#12110F")
	ColorVermilion     = ui.Hex("#C4462B")
	ColorVermilionHov  = ui.Hex("#B23D24")
	ColorVermilionAct  = ui.Hex("#9E3520")
	ColorWarmHighlight = ui.Hex("#FBF2E6")
	ColorDangerSoft    = ui.Hex("#FBECE7")
	ColorDangerInk     = ui.Hex("#C4462B")
	ColorSuccessSoft   = ui.Hex("#E7F1EB")
	ColorSuccessInk    = ui.Hex("#2F7A5B")

	// Warm, low-contrast shadow tint shared by every raised surface.
	colorPaperShadow = ui.RGBA(74, 56, 30, 0.06)
)

// SurfacePalette defines the surface, ink, and frosted-glass color tokens.
type SurfacePalette struct {
	Canvas       ui.Color
	Card         ui.Color
	SoftPanel    ui.Color
	Border       ui.Color
	Ink          ui.Color
	InkSecondary ui.Color
	InkMuted     ui.Color
	Accent       ui.Color
	AccentText   ui.Color
	GlassTint    ui.Color
	GlassBorder  ui.Color
}

// DefaultPalette returns the Paper Notebook surface palette.
func DefaultPalette() SurfacePalette {
	return SurfacePalette{
		Canvas:       ColorCanvasBg,
		Card:         ColorCardBg,
		SoftPanel:    ColorSoftPanel,
		Border:       ColorBorderSoft,
		Ink:          ColorInkPrimary,
		InkSecondary: ColorInkSecondary,
		InkMuted:     ColorInkMuted,
		Accent:       ColorBrandAccent,
		AccentText:   ui.Hex("#FFFFFF"),
		GlassTint:    ColorCardBg.Alpha(0.90),
		GlassBorder:  ColorBorderSoft,
	}
}

// OrbColorSet defines harmonious mineral colorway tokens for an OrbTheme.
type OrbColorSet struct {
	Core      ui.Color
	Mid       ui.Color
	Rim       ui.Color
	Aura      ui.Color
	CardTint  ui.Color
	BadgeBg   ui.Color
	BadgeText ui.Color
}

// ColorsForTheme returns the muted mineral pigment palette for an idea theme:
// 石青 (sky), 赭黄 (amber), 松绿 (mint), 藤紫 (lavender) and 朱砂 (coral).
// They are deliberately desaturated so a screen full of ideas reads as one
// calm page rather than a rainbow.
func ColorsForTheme(t domain.OrbTheme) OrbColorSet {
	switch t {
	case domain.ThemeSky:
		return OrbColorSet{
			Core:      ui.Hex("#E6EEF3"),
			Mid:       ui.Hex("#3D6A8C"),
			Rim:       ui.Hex("#2E5574"),
			Aura:      ui.Hex("#7FA4C2").Alpha(0.30),
			CardTint:  ui.Hex("#F3F6F7"),
			BadgeBg:   ui.Hex("#E6EEF3"),
			BadgeText: ui.Hex("#365F7E"),
		}
	case domain.ThemeAmber:
		return OrbColorSet{
			Core:      ui.Hex("#F6ECDA"),
			Mid:       ui.Hex("#B07828"),
			Rim:       ui.Hex("#8C5D1C"),
			Aura:      ui.Hex("#DDAE5E").Alpha(0.30),
			CardTint:  ui.Hex("#FBF6EC"),
			BadgeBg:   ui.Hex("#F5EBD9"),
			BadgeText: ui.Hex("#8F6123"),
		}
	case domain.ThemeMint:
		return OrbColorSet{
			Core:      ui.Hex("#E3EFE8"),
			Mid:       ui.Hex("#3A7A5D"),
			Rim:       ui.Hex("#2B5E47"),
			Aura:      ui.Hex("#76B398").Alpha(0.28),
			CardTint:  ui.Hex("#F1F6F2"),
			BadgeBg:   ui.Hex("#E3EEE7"),
			BadgeText: ui.Hex("#326D53"),
		}
	case domain.ThemeLavender:
		return OrbColorSet{
			Core:      ui.Hex("#EDE8F3"),
			Mid:       ui.Hex("#735A99"),
			Rim:       ui.Hex("#5B457F"),
			Aura:      ui.Hex("#A995C9").Alpha(0.30),
			CardTint:  ui.Hex("#F6F3F8"),
			BadgeBg:   ui.Hex("#ECE6F2"),
			BadgeText: ui.Hex("#654F89"),
		}
	default: // ThemeCoral
		return OrbColorSet{
			Core:      ui.Hex("#F9E8E2"),
			Mid:       ui.Hex("#C4462B"),
			Rim:       ui.Hex("#9E3520"),
			Aura:      ui.Hex("#E58C72").Alpha(0.28),
			CardTint:  ui.Hex("#FCF4F0"),
			BadgeBg:   ui.Hex("#F8E7E0"),
			BadgeText: ui.Hex("#AE4129"),
		}
	}
}

// NeromancerTheme builds the Paper Notebook theme for MyGo native widgets.
func NeromancerTheme() *ui.Theme {
	pal := DefaultPalette()
	t := ui.LightTheme()
	t.SurfacePressed = ColorSecondaryHov
	t.AccentHover = ColorBrandHover
	t.AccentPressed = ColorBrandPressed
	t.Danger = ColorDangerInk
	t.Success = ColorSuccessInk
	t.Warning = ui.Hex("#B07828")
	t.Dark = false
	t.Background = pal.Canvas
	t.Surface = pal.Card
	t.SurfaceHover = pal.SoftPanel
	t.Border = pal.Border
	t.Text = pal.Ink
	t.TextMuted = pal.InkSecondary
	t.Accent = pal.Accent
	t.AccentText = pal.AccentText
	t.InactiveAccent = pal.Accent.Alpha(0.72)
	t.Selection = pal.Accent.Alpha(0.16)
	t.Focus = pal.Accent.Alpha(0.45)
	t.Radius = RadiusControl
	t.Spacing = 4
	t.FontSize = FontBody
	return t
}

// StyleSurfaceCard applies the unified paper card: warm off-white sheet, a
// hairline edge that only just separates it from the canvas, and a soft,
// wide shadow so cards feel laid on the desk rather than boxed in.
func StyleSurfaceCard(el ui.Element, pal SurfacePalette) ui.Element {
	return el.
		Radius(RadiusCard).
		Background(pal.Card).
		Border(1, pal.Border.Alpha(0.55)).
		Shadow(0, 4, 18, 0, colorPaperShadow)
}

// SectionEyebrow renders the small, quiet label that opens a dashboard
// section. A short cinnabar tick keeps sections scannable without boxing
// every title in bold ink.
func SectionEyebrow(c *ui.Context, pal SurfacePalette, label string, accent bool) ui.Element {
	col := pal.InkMuted
	if accent {
		col = ColorVermilion
	}
	return ui.Row(c).Gap(7).AlignItems(ui.Center).Shrink(1).MinWidth(0).Children(func() {
		ui.Box(c).Size(10, 2).Radius(1).Background(col).Shrink(0)
		ui.Text(c, label).FontSize(FontMeta).FontWeight(600).LetterSpacing(0.6).
			TextColor(col).SingleLine()
	})
}

// QuietTagChip renders a neutral, non-interactive tag label. Tags used to
// borrow each idea's theme colour, which turned lists into confetti; now
// they all share one neutral chip and the idea icon carries the hue.
func QuietTagChip(c *ui.Context, pal SurfacePalette, label string) ui.Element {
	return ui.Box(c).Padding(2.5, 8).Radius(RadiusTag).
		Background(pal.SoftPanel).
		Children(func() {
			ui.Text(c, label).FontSize(FontCaption).FontWeight(500).
				TextColor(pal.InkSecondary).SingleLine()
		})
}

// SheetHeaderProps configures the unified header rendered at the top of every bottom sheet.
type SheetHeaderProps struct {
	Icon       *ui.SVG
	Title      string
	BadgeText  string
	ExtraBadge func()
	Subtitle   string
	CloseKey   string
	CloseLabel string
	OnClose    func()
}

// RenderSheetHeader renders a consistent sheet header + 1px divider across all bottom sheets.
func RenderSheetHeader(c *ui.Context, pal SurfacePalette, p SheetHeaderProps) {
	closeLbl := p.CloseLabel
	if closeLbl == "" {
		closeLbl = "关闭"
	}
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
					if p.Icon != nil {
						ui.Icon(c, p.Icon).Size(17, 17).TextColor(pal.Ink).Shrink(0)
					}
					ui.Text(c, p.Title).FontSize(FontTitle).Bold().TextColor(pal.Ink)
					if p.BadgeText != "" {
						ui.Text(c, p.BadgeText).
							FontSize(FontCaption).FontWeight(600).FontFeatures("tnum").
							Padding(2, 8).Radius(RadiusPill).
							Background(pal.SoftPanel).Border(1, pal.Border.Alpha(0.65)).
							TextColor(pal.InkSecondary).Shrink(0)
					}
					if p.ExtraBadge != nil {
						p.ExtraBadge()
					}
				})
				if sub := strings.TrimSpace(p.Subtitle); sub != "" {
					ui.Text(c, sub).FontSize(FontMeta).TextColor(pal.InkMuted).SingleLine()
				}
			})

			if GhostIconAction(c, p.CloseKey, IconClose, closeLbl, false).Clicked() && p.OnClose != nil {
				p.OnClose()
			}
		})

		ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.75))
	})
}

// RenderSearchBar builds the unified search field shared between Cards and Graph archive views.
func RenderSearchBar(c *ui.Context, pal SurfacePalette, keyPrefix, placeholder, label string, query *string) {
	q := strings.TrimSpace(*query)
	ui.Row(c).Key(keyPrefix + "_bar").FillWidth().Padding(8, 12).Gap(8).AlignItems(ui.Center).
		Radius(RadiusControl).
		Background(pal.Card).
		Border(1, pal.Border.Alpha(0.75)).
		Shadow(0, 2, 8, 0, ui.RGBA(52, 40, 22, 0.03)).
		Role(ui.RoleSearch).
		Children(func() {
			ui.Icon(c, IconSearch).Size(14, 14).TextColor(pal.InkMuted).Shrink(0)
			ui.TextInputBase(c, query).
				Placeholder(placeholder).
				PlaceholderColor(pal.InkMuted).
				TextColor(pal.Ink).
				FontSize(FontBody).
				Label(label).
				Search().
				Grow(1).MinWidth(0)
			if q != "" {
				if GhostIconAction(c, keyPrefix+"_clear", IconClose, "清空搜索", false).
					Size(24, 24).Clicked() {
					*query = ""
				}
			}
		})
}

// DrawMemoryOrb paints a luminous glass Memory Orb onto canvas r using the Kage shader pipeline.
func DrawMemoryOrb(p *ui.Painter, r ui.Rect, theme domain.OrbTheme, weight float64, motif string, selected bool) {
	DrawAnimatedMemoryOrb(p, r, theme, weight, 0.35, 0.25, motif, selected)
}

// DrawAnimatedMemoryOrb paints a phase-animated luminous glass Memory Orb via Kage shader.
func DrawAnimatedMemoryOrb(p *ui.Painter, r ui.Rect, theme domain.OrbTheme, weight float64, phase, energy float32, motif string, selected bool) {
	DrawShaderOrb(p, r, theme, weight, phase, energy, motif, selected)
}

func drawOrbMotif(p *ui.Painter, cx, cy, scale float32, motif string, col ui.Color) {
	switch motif {
	case "petals":
		for i := 0; i < 4; i++ {
			angle := float64(i) * math.Pi / 2.0
			px := cx + float32(math.Cos(angle))*scale*0.36
			py := cy + float32(math.Sin(angle))*scale*0.36
			var petal ui.Path
			petal.Circle(px, py, max(2, scale*0.32))
			p.StrokePath(&petal, 1.3, col)
		}
	case "orbit":
		var ring ui.Path
		ring.Circle(cx, cy, scale*0.72)
		p.StrokePath(&ring, 1.3, col)
		var dot ui.Path
		dot.Circle(cx+scale*0.52, cy-scale*0.48, max(2.2, scale*0.15))
		p.FillPath(&dot, col)
	case "wave":
		var wave ui.Path
		wave.MoveTo(cx-scale*0.8, cy)
		wave.QuadTo(cx-scale*0.4, cy-scale*0.55, cx, cy)
		wave.QuadTo(cx+scale*0.4, cy+scale*0.55, cx+scale*0.8, cy)
		p.StrokePath(&wave, 1.6, col)
	case "prism":
		var tri ui.Path
		tri.MoveTo(cx, cy-scale*0.65)
		tri.LineTo(cx+scale*0.60, cy+scale*0.45)
		tri.LineTo(cx-scale*0.60, cy+scale*0.45)
		tri.Close()
		p.StrokePath(&tri, 1.4, col)
	default: // constellation / sprout
		pts := [][2]float32{
			{cx - scale*0.45, cy + scale*0.25},
			{cx - scale*0.05, cy - scale*0.35},
			{cx + scale*0.48, cy - scale*0.10},
		}
		p.StrokePolyline(pts, 1.3, col)
		for _, pt := range pts {
			var star ui.Path
			star.Circle(pt[0], pt[1], max(1.8, scale*0.14))
			p.FillPath(&star, col)
		}
	}
}

// DrawNavSparkIcon paints a clean orb/spark icon.
func DrawNavSparkIcon(p *ui.Painter, r ui.Rect, col ui.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	rad := min(r.W, r.H) * 0.34
	var circle ui.Path
	circle.Circle(cx, cy, rad)
	p.StrokePath(&circle, 1.8, col)
	var core ui.Path
	core.Circle(cx-rad*0.28, cy-rad*0.28, max(2, rad*0.28))
	p.FillPath(&core, col)
}

// DrawNavMindIcon paints a constellation/directory node icon.
func DrawNavMindIcon(p *ui.Painter, r ui.Rect, col ui.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	s := min(r.W, r.H) * 0.34
	pts := [][2]float32{
		{cx - s, cy + s*0.6},
		{cx, cy - s*0.8},
		{cx + s, cy + s*0.5},
	}
	p.StrokePolyline(pts, 1.7, col)
	for _, pt := range pts {
		var dot ui.Path
		dot.Circle(pt[0], pt[1], 2.6)
		p.FillPath(&dot, col)
	}
}

// DrawNavRoamIcon paints an orbit/collision icon.
func DrawNavRoamIcon(p *ui.Painter, r ui.Rect, col ui.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	s := min(r.W, r.H) * 0.35
	var c1, c2 ui.Path
	c1.Circle(cx-s*0.28, cy, s*0.56)
	c2.Circle(cx+s*0.28, cy, s*0.56)
	p.StrokePath(&c1, 1.7, col)
	p.StrokePath(&c2, 1.7, col)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
