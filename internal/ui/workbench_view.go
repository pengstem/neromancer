package ui

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

const workbenchDialHover = -3

func hitSideDial(localX, localY float32, slots int) bool {
	if slots < 1 {
		return false
	}
	cx := -(orbDialGap + orbDialItemSize*0.5 + float32(slots-1)*(orbDialItemSize+orbDialGap))
	cy := orbDialMainSize * 0.5
	dx := localX - cx
	dy := localY - cy
	return dx*dx+dy*dy <= 30*30
}

func hitWorkbenchDial(localX, localY float32) bool {
	return hitSideDial(localX, localY, 2)
}

func (a *App) openWorkbench() {
	a.closeOrbDials()
	a.closeTimeline()
	a.WorkbenchOpen = true
	if a.workbenchMode != workbenchAnimation && a.workbenchWeb == nil {
		a.openWorkbenchWeb()
	}
	if a.WorkbenchZoom < 0.6 {
		a.WorkbenchZoom = 1
	}
	if a.WorkbenchArtifact.ID == "" && a.Deps.Visual != nil {
		arts, err := a.Deps.Visual.List()
		if err == nil && len(arts) > 0 {
			a.WorkbenchArtifact = arts[0]
			a.WorkbenchStatus = domain.VisualReady
		}
	}
}

func (a *App) closeWorkbench() {
	a.WorkbenchOpen = false
	a.WorkbenchFull = false
	a.WorkbenchPlaying = false
	a.closeWorkbenchWeb()
	a.manimVideo.cancelRender()
	if a.workbenchStop != nil {
		a.workbenchStop()
	}
}

func (a *App) submitWorkbench() {
	text := strings.TrimSpace(a.WorkbenchDraft)
	if text == "" {
		a.WorkbenchStatus = domain.VisualFailed
		a.WorkbenchNote = "先说一句想看的"
		return
	}
	a.WorkbenchLastPrompt = text
	wasRevise := a.WorkbenchArtifact.ID != "" && a.WorkbenchStatus == domain.VisualReady
	a.WorkbenchRetryRevise = wasRevise
	opt := service.VisualOptions{NotifyTask: func(id string) {
		a.Dispatch(func() { a.WorkbenchTaskID = id })
	}}
	if wasRevise {
		id := a.WorkbenchArtifact.ID
		version := a.WorkbenchArtifact.Current
		a.runWorkbench(func(ctx context.Context) (domain.VisualArtifact, error) {
			return a.Deps.Visual.Revise(ctx, id, version, text, opt)
		})
		return
	}
	a.runWorkbench(func(ctx context.Context) (domain.VisualArtifact, error) {
		return a.Deps.Visual.Generate(ctx, text, opt)
	})
}

func (a *App) retryWorkbench() {
	a.WorkbenchDraft = a.WorkbenchLastPrompt
	if a.WorkbenchRetryRevise && a.WorkbenchArtifact.ID != "" {
		a.WorkbenchStatus = domain.VisualReady
	}
	a.submitWorkbench()
}

func (a *App) cancelWorkbench() {
	if a.Deps.Visual != nil && a.WorkbenchTaskID != "" {
		_ = a.Deps.Visual.Cancel(a.WorkbenchTaskID)
	}
	if a.workbenchStop != nil {
		a.workbenchStop()
	}
}

func (a *App) useWorkbenchVersion(n int) {
	if a.Deps.Visual == nil || a.WorkbenchArtifact.ID == "" {
		return
	}
	art, err := a.Deps.Visual.UseVersion(a.WorkbenchArtifact.ID, n)
	if err != nil {
		a.WorkbenchNote = err.Error()
		return
	}
	a.WorkbenchArtifact = art
	a.WorkbenchStatus = domain.VisualReady
	a.WorkbenchFrame = 0
	a.WorkbenchPlaying = false
	a.WorkbenchNote = ""
}

func (a *App) runWorkbench(work func(ctx context.Context) (domain.VisualArtifact, error)) {
	if a.Deps.Visual == nil {
		a.WorkbenchStatus = domain.VisualFailed
		a.WorkbenchNote = "工作台还没准备好"
		return
	}
	if a.workbenchStop != nil {
		a.workbenchStop()
	}
	ctx, stop := context.WithCancel(context.Background())
	a.workbenchGen++
	gen := a.workbenchGen
	a.workbenchStop = stop
	a.WorkbenchBusy = true
	a.WorkbenchStatus = domain.VisualGenerating
	a.WorkbenchNote = ""
	a.WorkbenchTaskID = ""
	go func() {
		art, err := work(ctx)
		a.Dispatch(func() {
			if a.workbenchGen != gen {
				return
			}
			a.workbenchStop = nil
			a.finishWorkbench(art, err)
		})
	}()
}

func (a *App) finishWorkbench(art domain.VisualArtifact, err error) {
	a.WorkbenchBusy = false
	if errors.Is(err, context.Canceled) || errors.Is(err, service.ErrVisualCanceled) || art.Status == domain.VisualCanceled {
		a.WorkbenchStatus = domain.VisualCanceled
		a.WorkbenchNote = "已经停了"
		return
	}
	if err != nil {
		a.WorkbenchStatus = domain.VisualFailed
		a.WorkbenchNote = err.Error()
		return
	}
	a.WorkbenchArtifact = art
	a.WorkbenchStatus = domain.VisualReady
	a.WorkbenchFrame = 0
	a.WorkbenchPlaying = false
	a.WorkbenchZoom = 1
	a.WorkbenchPanX = 0
	a.WorkbenchPanY = 0
	a.WorkbenchDraft = ""
	a.WorkbenchNote = ""
}

func (a *App) renderWorkbench(c *ui.Context) {
	if !a.WorkbenchOpen {
		return
	}
	pal := a.Palette()
	top, _, bottom, _ := c.SafeArea()
	ui.Column(c).Key("workbench_page").Absolute().Fill().ZIndex(86).Background(pal.Canvas).Children(func() {
		a.stepWorkbench(c)
		if !a.WorkbenchFull {
			ui.Row(c).FillWidth().Padding(top+12, 16, 0, 16).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "工作台").FontSize(FontTitle).Bold().TextColor(pal.Ink).Grow(1)
				if a.workbenchMode == workbenchAnimation && GhostIconAction(c, "workbench_full", IconImage, "全屏看", false).Clicked() {
					a.WorkbenchFull = true
				}
				if GhostIconAction(c, "workbench_close", IconClose, "离开工作台", false).Clicked() {
					mygo.Haptics.Selection()
					a.closeWorkbench()
				}
			})
		}
		if !a.WorkbenchFull {
			a.renderWorkbenchModes(c, pal)
		}
		if a.workbenchMode != workbenchAnimation {
			a.renderWorkbenchWeb(c, pal, bottom)
			return
		}
		a.renderWorkbenchStage(c, pal)
		if a.WorkbenchFull {
			ui.Row(c).FillWidth().Padding(8, 16, 12+bottom, 16).AlignItems(ui.Center).Children(func() {
				if GhostIconAction(c, "workbench_exit_full", IconClose, "退出全屏", false).Clicked() {
					a.WorkbenchFull = false
				}
				ui.Box(c).Grow(1)
				a.renderWorkbenchPlayback(c, pal)
			})
			return
		}
		a.renderWorkbenchVersions(c, pal)
		a.renderWorkbenchPlayback(c, pal)
		a.renderManimVideo(c, pal)
		a.renderWorkbenchPrompt(c, pal, bottom)
	})
}

func (a *App) stepWorkbench(c *ui.Context) {
	look, ok := a.WorkbenchArtifact.CurrentVersion()
	if !ok || look.Kind != domain.VisualLesson || !a.WorkbenchPlaying || len(look.Frames) == 0 {
		return
	}
	c.AnimationFrame()
	now := c.Now()
	if a.workbenchTick.IsZero() {
		a.workbenchTick = now
		return
	}
	if now.Sub(a.workbenchTick) < 900*time.Millisecond {
		return
	}
	a.workbenchTick = now
	a.WorkbenchFrame++
	if a.WorkbenchFrame >= len(look.Frames) {
		a.WorkbenchFrame = 0
	}
}

func (a *App) renderWorkbenchStage(c *ui.Context, pal SurfacePalette) {
	stage := ui.Box(c).Key("workbench_stage").Grow(1).FillWidth().MinHeight(0).Margin(12, 16, 0, 16).
		Radius(18).Clip().Background(pal.SoftPanel).Border(1, pal.Border)
	stage.HandleInput(func(ev ui.InputEvent) bool {
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 {
				return false
			}
			a.workbenchDrag = true
			a.workbenchLastX = ev.X
			a.workbenchLastY = ev.Y
			return true
		case ui.InputPointerMove:
			if !a.workbenchDrag {
				return false
			}
			a.WorkbenchPanX += ev.X - a.workbenchLastX
			a.WorkbenchPanY += ev.Y - a.workbenchLastY
			a.workbenchLastX = ev.X
			a.workbenchLastY = ev.Y
			return true
		case ui.InputPointerUp:
			a.workbenchDrag = false
			return true
		}
		return false
	})
	stage.Children(func() {
		ui.Column(c).Fill().Center().Children(func() {
			ui.Box(c).Scale(a.WorkbenchZoom, a.WorkbenchZoom).
				TransformOrigin(0.5, 0.5).
				Translate(a.WorkbenchPanX, a.WorkbenchPanY).
				Children(func() {
					a.renderWorkbenchPicture(c, pal)
				})
		})
		if a.WorkbenchStatus == domain.VisualGenerating {
			ui.Box(c).Absolute().Fill().Background(pal.Canvas.Alpha(0.82)).Center().Children(func() {
				ui.Text(c, "正在画…").FontSize(FontTitle).Bold().TextColor(pal.Ink)
			})
		}
	})
}

func (a *App) renderWorkbenchPicture(c *ui.Context, pal SurfacePalette) {
	if a.WorkbenchStatus == domain.VisualFailed && a.WorkbenchArtifact.ID == "" {
		a.renderWorkbenchMessage(c, pal, "没画出来", a.WorkbenchNote)
		return
	}
	if a.WorkbenchStatus == domain.VisualCanceled && a.WorkbenchArtifact.ID == "" {
		a.renderWorkbenchMessage(c, pal, "已经停了", "刚才那句没有画完")
		return
	}
	look, ok := a.WorkbenchArtifact.CurrentVersion()
	if !ok {
		a.renderWorkbenchMessage(c, pal, "说一句想看的", "可以说排列，或者空洞卷积")
		return
	}
	if look.Kind == domain.VisualSketch {
		renderSketch(c, pal, look.Sketch)
		return
	}
	frame := domain.LessonFrame{}
	if n := len(look.Frames); n > 0 {
		idx := a.WorkbenchFrame
		if idx < 0 || idx >= n {
			idx = 0
		}
		frame = look.Frames[idx]
	}
	renderLessonFrame(c, pal, a.WorkbenchArtifact.Title, frame, a.WorkbenchFrame, len(look.Frames))
}

func (a *App) renderWorkbenchMessage(c *ui.Context, pal SurfacePalette, title, body string) {
	ui.Column(c).Width(260).Gap(8).Center().Children(func() {
		ui.Text(c, title).FontSize(FontTitle).Bold().TextColor(pal.Ink).Center()
		if body != "" {
			ui.Text(c, body).FontSize(FontBody).LineHeight(1.5).TextColor(pal.InkSecondary).Center()
		}
	})
}

func renderSketch(c *ui.Context, pal SurfacePalette, scene domain.SketchScene) {
	vase := ui.Hex("#2456C8")
	lip := ui.Hex("#3E6FE0")
	bloom := ui.Hex("#E25B78")
	if scene.Vase == "琥珀" {
		vase = ui.Hex("#C9842F")
		lip = ui.Hex("#E2A85A")
		bloom = ui.Hex("#F2C14E")
	}
	leaf := ui.Hex("#2F8F5B")
	n := scene.Tulips
	if n < 1 {
		n = 1
	}
	if n > 7 {
		n = 7
	}
	ui.Box(c).Width(280).Height(320).Children(func() {
		ui.Box(c).Absolute().Left(36).Bottom(36).Width(208).Height(3).Radius(2).Background(pal.Border)
		ui.Box(c).Absolute().Left(98).Bottom(40).Width(84).Height(108).Radius(40).Background(vase)
		ui.Box(c).Absolute().Left(114).Bottom(136).Width(52).Height(22).Radius(8).Background(lip)
		span := float32(168)
		step := span / float32(n)
		left0 := float32(140) - span/2
		for i := 0; i < n; i++ {
			x := left0 + step*float32(i) + step/2
			stem := float32(64 + (i%3)*16)
			ui.Box(c).Key("tulip_stem_" + itoaSmall(i)).Absolute().Left(x).Bottom(150).Width(3).Height(stem).Background(leaf)
			ui.Box(c).Key("tulip_bloom_"+itoaSmall(i)).Absolute().Left(x-12).Bottom(150+stem-6).Size(26, 26).Radius(13).Background(bloom)
		}
		ui.Text(c, scene.Note).Absolute().Left(16).Bottom(8).FontSize(FontBody).TextColor(pal.Ink)
	})
}

func renderLessonFrame(c *ui.Context, pal SurfacePalette, title string, frame domain.LessonFrame, index, total int) {
	ui.Column(c).Width(300).Gap(14).Padding(8).Children(func() {
		ui.Text(c, title).FontSize(FontBody).Bold().TextColor(pal.InkSecondary)
		ui.Text(c, frame.Caption).FontSize(FontTitle).Bold().TextColor(pal.Ink).LineHeight(1.35)
		if frame.Grid > 0 {
			renderLessonGrid(c, pal, frame)
		} else {
			renderLessonChips(c, pal, "已选", frame.Path, frame.Done)
			renderLessonChips(c, pal, "还在旁边", frame.Left, false)
		}
		if total > 0 {
			ui.Textf(c, "第 %d 步，共 %d 步", index+1, total).FontSize(FontBody).TextColor(pal.InkMuted)
		}
	})
}

func renderLessonChips(c *ui.Context, pal SurfacePalette, label string, items []string, done bool) {
	if len(items) == 0 && label != "已选" {
		return
	}
	ui.Column(c).Gap(6).Children(func() {
		ui.Text(c, label).FontSize(FontBody).TextColor(pal.InkMuted)
		ui.Row(c).Gap(8).Wrap().Children(func() {
			if len(items) == 0 {
				ui.Text(c, "还没有").FontSize(FontBody).TextColor(pal.InkSecondary)
				return
			}
			bg := pal.Card
			fg := pal.Ink
			if done {
				bg = pal.Accent
				fg = pal.AccentText
			}
			for _, item := range items {
				ui.Box(c).Key("chip_"+label+"_"+item).Padding(6, 12).Radius(14).Background(bg).Children(func() {
					ui.Text(c, item).FontSize(FontBody).TextColor(fg)
				})
			}
		})
	})
}

func renderLessonGrid(c *ui.Context, pal SurfacePalette, frame domain.LessonFrame) {
	n := frame.Grid
	lit := map[int]bool{}
	for _, i := range frame.On {
		lit[i] = true
	}
	cell := ui.Hex("#2456C8")
	if frame.Amber {
		cell = ui.Hex("#C9842F")
	}
	ui.Column(c).Gap(6).Children(func() {
		for r := 0; r < n; r++ {
			row := r
			ui.Row(c).Gap(6).Children(func() {
				for col := 0; col < n; col++ {
					bg := pal.Card
					if lit[row*n+col] {
						bg = cell
					}
					ui.Box(c).Key("grid_"+itoaSmall(row)+"_"+itoaSmall(col)).Size(28, 28).Radius(6).Background(bg)
				}
			})
		}
	})
}

func (a *App) renderWorkbenchVersions(c *ui.Context, pal SurfacePalette) {
	art := a.WorkbenchArtifact
	if len(art.Versions) == 0 {
		return
	}
	ui.Column(c).FillWidth().Padding(8, 16, 0, 16).Gap(6).Children(func() {
		if len(art.Versions) > 1 {
			ui.Text(c, "每一版都留着。最后一版不一定最满意。").FontSize(12).TextColor(pal.InkMuted)
		}
		if cur, ok := art.CurrentVersion(); ok && cur.Instruction != "" {
			line := cur.Instruction
			if cur.Parent > 0 {
				line = "从第" + itoaSmall(cur.Parent) + "版改来 · " + line
			}
			if art.Current < art.NewestNumber() {
				line = "正在看这一版 · " + line
			}
			ui.Text(c, line).FontSize(FontBody).TextColor(pal.InkSecondary).SingleLine()
		}
		ui.ScrollHorizontal(c).FillWidth().Height(44).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				for _, v := range art.Versions {
					n := v.Number
					label := "第" + itoaSmall(n) + "版"
					if workbenchTextButton(c, "wb_ver_"+itoaSmall(n), label, n == art.Current, pal).Clicked() {
						a.useWorkbenchVersion(n)
					}
				}
			})
		})
	})
}

func (a *App) renderWorkbenchPlayback(c *ui.Context, pal SurfacePalette) {
	look, ok := a.WorkbenchArtifact.CurrentVersion()
	if !ok || look.Kind != domain.VisualLesson || len(look.Frames) == 0 || a.WorkbenchBusy {
		return
	}
	playLabel := "播放"
	if a.WorkbenchPlaying {
		playLabel = "暂停"
	}
	ui.Row(c).FillWidth().Padding(8, 16, 0, 16).Gap(8).AlignItems(ui.Center).Children(func() {
		if workbenchTextButton(c, "wb_prev", "上一步", false, pal).Clicked() {
			a.nudgeWorkbenchFrame(-1, len(look.Frames))
		}
		if workbenchTextButton(c, "wb_play", playLabel, a.WorkbenchPlaying, pal).Clicked() {
			a.WorkbenchPlaying = !a.WorkbenchPlaying
			a.workbenchTick = time.Time{}
		}
		if workbenchTextButton(c, "wb_next", "下一步", false, pal).Clicked() {
			a.nudgeWorkbenchFrame(1, len(look.Frames))
		}
		if workbenchTextButton(c, "wb_zoom_in", "放大", false, pal).Clicked() {
			a.WorkbenchZoom += 0.25
			if a.WorkbenchZoom > 3 {
				a.WorkbenchZoom = 3
			}
		}
		if workbenchTextButton(c, "wb_zoom_out", "缩小", false, pal).Clicked() {
			a.WorkbenchZoom -= 0.25
			if a.WorkbenchZoom < 0.6 {
				a.WorkbenchZoom = 0.6
			}
		}
	})
}

func (a *App) nudgeWorkbenchFrame(delta, n int) {
	a.WorkbenchPlaying = false
	if n <= 0 {
		return
	}
	a.WorkbenchFrame = (a.WorkbenchFrame + delta + n) % n
}

func (a *App) renderWorkbenchPrompt(c *ui.Context, pal SurfacePalette, bottom float32) {
	ui.Column(c).FillWidth().Padding(8, 16, 12+bottom, 16).Gap(8).Children(func() {
		if a.WorkbenchNote != "" && a.WorkbenchStatus != domain.VisualReady {
			ui.Text(c, a.WorkbenchNote).FontSize(FontBody).TextColor(pal.InkSecondary)
		}
		if a.WorkbenchBusy {
			if workbenchTextButton(c, "wb_cancel", "取消", false, pal).Clicked() {
				a.cancelWorkbench()
			}
		} else {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				field := ui.TextInputBase(c.Key("workbench_draft"), &a.WorkbenchDraft).
					Placeholder("想看什么，或想怎么改").
					PlaceholderColor(pal.InkMuted).
					TextColor(pal.Ink).
					FontSize(FontBody).
					Label("想看什么，或想怎么改").
					Grow(1).MinWidth(0)
				if field.Submitted() {
					a.submitWorkbench()
				}
				label := "画出来"
				if a.WorkbenchArtifact.ID != "" && a.WorkbenchStatus == domain.VisualReady {
					if a.WorkbenchArtifact.Current < a.WorkbenchArtifact.NewestNumber() {
						label = "从这一版接着改"
					} else {
						label = "按这句改"
					}
				}
				if a.WorkbenchStatus == domain.VisualFailed || a.WorkbenchStatus == domain.VisualCanceled {
					if a.WorkbenchLastPrompt != "" {
						label = "再试一次"
					}
				}
				if workbenchTextButton(c, "wb_submit", label, true, pal).Clicked() {
					if label == "再试一次" {
						a.retryWorkbench()
					} else {
						a.submitWorkbench()
					}
				}
			})
			ui.Text(c, "现在是样稿。试试「排列」或「空洞卷积」。").
				FontSize(12).TextColor(pal.InkMuted)
		}
	})
}

func workbenchTextButton(c *ui.Context, key, label string, on bool, pal SurfacePalette) ui.Element {
	b := ui.ButtonBase(c).Key(key).Label(label).Height(36).Padding(0, 12).Radius(18).Center().Shrink(0)
	bg := pal.Card
	fg := pal.Ink
	border := pal.Border
	if on {
		bg = pal.Accent
		fg = pal.AccentText
		border = pal.Accent
	}
	b.Background(bg).TextColor(fg).Border(1, border).Cursor(ui.CursorPointer)
	b.Children(func() {
		ui.Text(c, label).FontSize(FontBody).TextColor(fg).SingleLine()
	})
	return b
}

func itoaSmall(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [12]byte
	i := len(digits)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		digits[i] = '-'
	}
	return string(digits[i:])
}

func (a *App) renderWorkbenchDialButton(c *ui.Context, rightPad, bottomPad float32) {
	target := float32(0)
	if a.CaptureDialOpen {
		target = 1
	}
	btn := ui.ButtonBase(c).Key("dash_dial_workbench").Bind(&a.WorkbenchDialHandle)
	prog := btn.AnimateTo("workbench_out", target, ui.Animation{
		Spring: ui.SpringOptions{Duration: 370 * time.Millisecond, Bounce: 0.14},
	})
	alpha := clamp01f(prog * 1.35)
	startRight := rightPad + orbDialMainSize
	openRight := startRight + orbDialGap + orbDialItemSize + orbDialGap
	right := startRight + (openRight-startRight)*prog
	bottom := bottomPad + (orbDialMainSize-orbDialItemSize)*0.5

	hovered := a.CaptureDialOpen && a.OrbDial.HoverIdx == workbenchDialHover
	bg := orbMonoWhite
	fg := orbMonoBlack
	border := orbMonoBorderLight
	if hovered || btn.Pressed() {
		bg = orbMonoBlack
		fg = orbMonoWhite
		border = orbMonoBlack
	}
	btn.Absolute().Right(right).Bottom(bottom).
		Size(orbDialItemSize, orbDialItemSize).Radius(orbDialItemSize*0.5).Center().
		Background(bg).Border(1, border).TextColor(fg).
		Opacity(alpha).
		Shadow(0, 5, 14, 0, ui.RGBA(0, 0, 0, 0.1*alpha)).
		FocusRing(false).
		Cursor(ui.CursorPointer).
		Label("工作台")
	if !a.CaptureDialOpen || alpha <= 0.2 {
		btn.PassThrough()
	} else {
		btn.OnClick(func() {
			mygo.Haptics.Selection()
			a.openWorkbench()
		})
	}
	btn.Children(func() {
		ui.Icon(c, IconBench).Size(20, 20).TextColor(fg)
	})
}
