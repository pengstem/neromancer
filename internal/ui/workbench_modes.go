package ui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type workbenchMode int

const (
	workbenchAnimation workbenchMode = iota
	workbenchPlane
	workbenchModel
	workbenchRedBlack
)

const redBlackSamplePrompt = "用带数字的圆点和箭头演示红黑树的左左插入。先画 10 是黑根、5 是红色左孩子；再把红色 3 插到 5 左下；把 5 染黑、10 染红；最后绕 10 右旋，得到黑根 5 和红色孩子 3、10。"

func (a *App) renderWorkbenchModes(c *ui.Context, pal SurfacePalette) {
	tools := [...]struct {
		mode  workbenchMode
		label string
		icon  *ui.SVG
	}{
		{workbenchPlane, "平面", IconQuill},
		{workbenchAnimation, "动画", IconFilmstrip},
		{workbenchModel, "3D", IconPrism},
	}
	ui.Box(c).FillWidth().Padding(8, 16, 0, 16).Children(func() {
		tabs := ui.TabsBase(c.Key("workbench_tools"), &a.workbenchTab, len(tools))
		tabs.List.FillWidth().Padding(0, 4).Radius(12).Background(pal.Card).Children(func() {
			for i, item := range tools {
				active := a.workbenchTab == i
				fg, weight := pal.InkSecondary, 500
				if active {
					fg, weight = ColorVermilion, 700
				}
				tabs.Tab(i).Label(item.label).Grow(1).MinWidth(0).Height(44).Center().Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, item.icon).Size(17, 17).TextColor(fg)
						ui.Text(c, item.label).FontSize(FontBody).FontWeight(weight).TextColor(fg)
					})
					if active {
						ui.Box(c).Absolute().Bottom(0).Left(20).Right(20).Height(2).Radius(1).Background(fg)
					}
				})
			}
		})
		if i := a.workbenchTab; i >= 0 && i < len(tools) {
			a.selectWorkbenchMode(tools[i].mode)
		}
	})
}

func (a *App) selectWorkbenchMode(mode workbenchMode) {
	if mode == a.workbenchMode {
		return
	}
	a.pauseWorkbench()
	a.closeWorkbenchLibrary()
	a.closeWorkbenchWeb()
	a.WorkbenchFull = false
	a.workbenchMode = mode
	if mode == workbenchAnimation {
		a.workbenchTab = 1
	}
	if mode != workbenchAnimation {
		a.openWorkbenchWeb()
	}
}

func (a *App) closeWorkbenchWeb() {
	if a.workbenchWeb != nil {
		a.workbenchWeb.Destroy()
		a.workbenchWeb = nil
	}
	a.workbenchWebError = ""
	a.workbenchWebReopenAt = time.Time{}
}

func (a *App) openWorkbenchWeb() {
	a.loadWorkbenchWeb(false)
}

func (a *App) loadWorkbenchWeb(resume bool) {
	if a.MainWin == nil {
		a.workbenchWebError = "当前窗口打不开这个工具。"
		return
	}
	url := "/index.html#sketch"
	switch a.workbenchMode {
	case workbenchModel:
		url = "/index.html#model"
	case workbenchRedBlack:
		url = "/samples/red-black-tree.html"
		if resume {
			url += "?resume=1"
		}
	}
	view, err := a.MainWin.NewWebView(mygo.WebViewOptions{
		URL:  url,
		Page: mygo.PageOptions{Untrusted: true},
	})
	if err != nil {
		a.workbenchWebError = "这个工具没打开，可能缺少系统网页组件。"
		return
	}
	a.workbenchWeb = view
	a.workbenchWebError = ""
}

func (a *App) renderWorkbenchWebPane(c *ui.Context, pal SurfacePalette) {
	if !a.workbenchWebReopenAt.IsZero() {
		if d := a.workbenchWebReopenAt.Sub(c.Now()); d > 0 {
			ui.Box(c).FillWidth().Grow(1)
			c.After(d)
			return
		}
		a.workbenchWebReopenAt = time.Time{}
		a.loadWorkbenchWeb(true)
	}
	if a.workbenchWeb != nil {
		ui.WebView(c, a.workbenchWeb).Key("workbench_web").FillWidth().Grow(1).MinHeight(0).Margin(10, 0, 0, 0)
	} else {
		ui.Column(c).FillWidth().Grow(1).Gap(10).Center().Children(func() {
			ui.Text(c, a.workbenchWebError).TextColor(pal.InkSecondary)
			if workbenchTextButton(c, "wb_web_retry", "重试", false, pal).Clicked() {
				a.openWorkbenchWeb()
			}
		})
	}
}

func (a *App) renderWorkbenchWeb(c *ui.Context, pal SurfacePalette, bottom float32) {
	a.renderWorkbenchWebPane(c, pal)
	message := "Excalidraw · 草稿存在本机，重要作品请从菜单导出。"
	if a.workbenchMode == workbenchModel {
		message = "混元生 3D 尚未接入，当前只能预览内置样例。"
	}
	ui.Text(c, message).Padding(8, 16, 10+bottom, 16).FontSize(FontMeta).TextColor(pal.InkSecondary)
}

func (a *App) renderRedBlackPresentation(c *ui.Context, pal SurfacePalette, top, right, bottom, left float32) {
	ui.Column(c).Fill().Padding(top, right, bottom, left).Children(func() {
		ui.Row(c).FillWidth().Padding(6, 16).Gap(8).AlignItems(ui.Center).Children(func() {
			if workbenchTextButton(c, "wb_exit_red_black", "返回动画", false, pal).Clicked() {
				a.selectWorkbenchMode(workbenchAnimation)
			}
			ui.Text(c, "红黑树样片").FontSize(FontTitle).Bold().TextColor(pal.Ink).Grow(1).MinWidth(0).SingleLine()
			if handheldWorkbench() {
				label := "横屏"
				if a.WorkbenchFull {
					label = "退出横屏"
				}
				if workbenchTextButton(c, "wb_rotate_red_black", label, false, pal).Clicked() {
					a.setRedBlackLandscape(!a.WorkbenchFull, c.Now())
				}
			}
		})
		if a.workbenchMode != workbenchRedBlack {
			return
		}
		a.renderWorkbenchWebPane(c, pal)
		ui.Row(c).FillWidth().Padding(6, 16).Justify(ui.End).Children(func() {
			a.renderTryRedBlack(c, pal)
		})
	})
}

func (a *App) setRedBlackLandscape(landscape bool, now time.Time) {
	a.WorkbenchFull = landscape
	// Remove the embedded native surface while Android resizes the window.
	// Otherwise some WebView compositors preserve stale tiles around the hole.
	a.closeWorkbenchWeb()
	a.workbenchWebReopenAt = now.Add(450 * time.Millisecond)
}

func (a *App) renderTryRedBlack(c *ui.Context, pal SurfacePalette) {
	if workbenchTextButton(c, "wb_try_red_black", "试做插入动画", true, pal).Disabled(a.WorkbenchBusy).Clicked() {
		a.selectWorkbenchMode(workbenchAnimation)
		a.newWorkbenchAnimation()
		a.WorkbenchDraft = redBlackSamplePrompt
	}
}
