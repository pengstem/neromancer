package ui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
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

func (a *App) renderWorkbench(c *ui.Context) {
	defer a.syncWorkbenchOrientation()
	if !a.WorkbenchOpen {
		return
	}
	pal := a.Palette()
	top, right, bottom, left := c.SafeArea()
	if !a.SettingsModalOpen && (a.WorkbenchFull || a.workbenchMode == workbenchRedBlack) && c.Shortcut(0, ui.KeyEscape) {
		if a.WorkbenchFull && a.workbenchMode == workbenchRedBlack {
			a.setRedBlackLandscape(false, c.Now())
		} else if a.WorkbenchFull {
			a.exitWorkbenchPresentation()
		} else {
			a.selectWorkbenchMode(workbenchAnimation)
		}
	}
	page := ui.Column(c).Key("workbench_page").Absolute().Fill().ZIndex(86).Background(pal.Canvas)
	if a.WorkbenchFull && a.workbenchMode != workbenchRedBlack {
		page.Padding(top, right, 0, left)
	}
	page.Children(func() {
		if a.workbenchMode == workbenchRedBlack {
			a.renderRedBlackPresentation(c, pal, top, right, bottom, left)
			return
		}
		a.stepWorkbench(c)
		if !a.WorkbenchFull {
			ui.Row(c).FillWidth().Padding(top+12, 16, 0, 16).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, "工作台").FontSize(FontTitle).Bold().TextColor(pal.Ink).Grow(1)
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
		if a.workbenchLibraryOpen {
			a.renderWorkbenchLibrary(c, pal, bottom)
			return
		}
		if a.WorkbenchArtifact.ID == "" && !a.WorkbenchFull {
			a.renderWorkbenchHome(c, pal, bottom)
			return
		}
		a.renderWorkbenchStage(c, pal)
		if a.WorkbenchFull {
			a.renderWorkbenchPlayback(c, pal)
			ui.Row(c).FillWidth().Padding(4, 16, 12+bottom, 16).Justify(ui.End).Children(func() {
				if GhostIconAction(c, "workbench_exit_full", IconClose, "退出全屏", false).Clicked() {
					a.exitWorkbenchPresentation()
				}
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
	if !ok || !a.WorkbenchPlaying || look.StepCount() == 0 {
		return
	}
	now := c.Now()
	if a.workbenchTick.IsZero() || now.Before(a.workbenchTick) {
		a.workbenchTick = now
	}
	if a.WorkbenchFrame < 0 || a.WorkbenchFrame >= look.StepCount() {
		a.WorkbenchFrame = 0
		a.workbenchMotion = false
	}
	elapsed := now.Sub(a.workbenchTick)
	duration := look.StepHold(a.WorkbenchFrame)
	if a.workbenchMotion {
		duration += domain.StoryboardTransition
	}
	if elapsed >= duration {
		a.WorkbenchFrame = (a.WorkbenchFrame + 1) % look.StepCount()
		a.workbenchTick = now
		elapsed = 0
		a.workbenchMotion = look.Storyboard != nil && a.WorkbenchFrame > 0 && !c.Preferences().ReduceMotion
		duration = look.StepHold(a.WorkbenchFrame)
		if a.workbenchMotion {
			duration += domain.StoryboardTransition
		}
	}
	if a.workbenchMotion && !c.Preferences().ReduceMotion && elapsed < domain.StoryboardTransition {
		c.AnimationFrame()
	} else {
		c.After(max(time.Millisecond, duration-elapsed))
	}
}

func (a *App) renderWorkbenchStage(c *ui.Context, pal SurfacePalette) {
	stage := ui.Box(c).Key("workbench_stage").Grow(1).AlignSelf(ui.Stretch).MinHeight(0).Margin(12, 16, 0, 16).
		Radius(18).Clip().Background(pal.SoftPanel).Border(1, pal.Border)
	if _, ok := a.WorkbenchArtifact.CurrentVersion(); ok {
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
	}
	stage.Children(func() {
		if look, ok := a.WorkbenchArtifact.CurrentVersion(); ok && look.Storyboard != nil && look.StepCount() > 0 {
			a.renderStoryboard(c, pal, look.Storyboard)
		} else {
			ui.Column(c).Fill().Center().Children(func() {
				ui.Box(c).Scale(a.WorkbenchZoom, a.WorkbenchZoom).
					TransformOrigin(0.5, 0.5).
					Translate(a.WorkbenchPanX, a.WorkbenchPanY).
					Children(func() {
						a.renderWorkbenchPicture(c, pal)
					})
			})
		}
		if a.WorkbenchStatus == domain.VisualGenerating {
			ui.Box(c).Absolute().Fill().Background(pal.Canvas.Alpha(0.82)).Center().Children(func() {
				ui.Text(c, "正在准备动画…").FontSize(FontTitle).Bold().TextColor(pal.Ink)
			})
		}
	})
}

func (a *App) renderWorkbenchPicture(c *ui.Context, pal SurfacePalette) {
	look, ok := a.WorkbenchArtifact.CurrentVersion()
	if !ok {
		title, body := "说一句想看的", "比如：用小球演示快速排序"
		switch a.WorkbenchStatus {
		case domain.VisualFailed:
			title, body = "这次没生成", a.WorkbenchNote
		case domain.VisualCanceled:
			title, body = "已经停了", "可以再试一次，或换个点子。"
		}
		a.renderWorkbenchMessage(c, pal, title, body)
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
					if workbenchTextButton(c, "wb_ver_"+itoaSmall(n), label, n == art.Current, pal).Disabled(a.WorkbenchBusy).Clicked() {
						a.useWorkbenchVersion(n)
					}
				}
			})
		})
	})
}

func (a *App) renderWorkbenchPlayback(c *ui.Context, pal SurfacePalette) {
	look, ok := a.WorkbenchArtifact.CurrentVersion()
	if !ok || look.StepCount() == 0 || a.WorkbenchBusy {
		return
	}
	playLabel := "播放"
	if a.WorkbenchPlaying {
		playLabel = "暂停"
	}
	ui.Row(c).FillWidth().Wrap().Padding(8, 16, 0, 16).Gap(8).AlignItems(ui.Center).Children(func() {
		if workbenchTextButton(c, "wb_prev", "上一步", false, pal).Clicked() {
			a.nudgeWorkbenchFrame(-1, look.StepCount())
		}
		if workbenchTextButton(c, "wb_play", playLabel, a.WorkbenchPlaying, pal).Clicked() {
			a.toggleWorkbenchPlayback()
		}
		if workbenchTextButton(c, "wb_next", "下一步", false, pal).Clicked() {
			a.nudgeWorkbenchFrame(1, look.StepCount())
		}
		if !a.WorkbenchFull {
			label := "全屏"
			if handheldWorkbench() {
				label = "横屏"
			}
			if workbenchTextButton(c, "wb_present_animation", label, false, pal).Clicked() {
				a.WorkbenchFull = true
			}
		}
		if handheldWorkbench() {
			return
		}
		if workbenchTextButton(c, "wb_zoom_in", "放大", false, pal).Clicked() {
			a.WorkbenchZoom = min(3, a.WorkbenchZoom+0.25)
		}
		if workbenchTextButton(c, "wb_zoom_out", "缩小", false, pal).Clicked() {
			a.WorkbenchZoom = max(0.6, a.WorkbenchZoom-0.25)
		}
	})
}

func (a *App) nudgeWorkbenchFrame(delta, n int) {
	a.pauseWorkbench()
	if n > 0 {
		a.WorkbenchFrame = (a.WorkbenchFrame + delta + n) % n
	}
}

func (a *App) renderWorkbenchPrompt(c *ui.Context, pal SurfacePalette, bottom float32) {
	ui.Column(c).FillWidth().Padding(8, 16, 12+bottom, 16).Gap(8).Children(func() {
		a.renderWorkbenchComposer(c, pal)
		if a.WorkbenchBusy {
			return
		}
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			if workbenchTextButton(c, "wb_new", "新动画", false, pal).Clicked() {
				a.newWorkbenchAnimation()
			}
			if workbenchTextButton(c, "wb_history", "历史动画", false, pal).Clicked() {
				a.toggleWorkbenchLibrary()
			}
			if workbenchTextButton(c, "wb_open_samples", "看样片", false, pal).Clicked() {
				a.selectWorkbenchMode(workbenchRedBlack)
			}
		})
	})
}

func (a *App) renderWorkbenchComposer(c *ui.Context, pal SurfacePalette) {
	if a.WorkbenchBusy {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "正在准备动画…").FontSize(FontBody).TextColor(pal.InkSecondary).Grow(1)
			if workbenchTextButton(c, "wb_cancel", "取消", false, pal).Clicked() {
				a.cancelWorkbench()
			}
		})
		return
	}
	if a.WorkbenchNote != "" {
		ui.Text(c, a.WorkbenchNote).FontSize(FontMeta).TextColor(pal.InkSecondary)
	}
	if a.workbenchNeedsSettings {
		ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
			if workbenchTextButton(c, "wb_ai_settings", "去 DeepSeek 设置", false, pal).Clicked() {
				a.openSettingsPrompt(settingsPromptUnavailable, a.WorkbenchNote)
			}
			if a.WorkbenchArtifact.ID == "" && workbenchTextButton(c, "wb_example", "看样例", false, pal).Clicked() {
				a.startWorkbenchExample()
			}
		})
	}
	placeholder, action := "描述你想看的画面", "生成动画"
	if a.WorkbenchArtifact.ID != "" {
		placeholder, action = "想让哪儿变一变？", "按这句改"
	}
	ui.Row(c).FillWidth().Padding(6, 7, 6, 12).Gap(8).AlignItems(ui.Center).
		Radius(12).Background(pal.Card).Border(1, pal.Border).Children(func() {
		field := ui.TextInputBase(c.Key("workbench_draft"), &a.WorkbenchDraft).
			Placeholder(placeholder).PlaceholderColor(pal.InkSecondary).
			TextColor(pal.Ink).FontSize(FontBody).Label("想看什么，或想怎么改").
			Grow(1).MinWidth(0)
		clicked := workbenchTextButton(c, "wb_submit", action, true, pal).Clicked()
		if field.Submitted() || clicked {
			a.submitWorkbench()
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
