package ui

import (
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
	ui.Row(c).FillWidth().Padding(10, 16, 0, 16).Gap(8).Children(func() {
		for _, tab := range []struct {
			mode       workbenchMode
			key, label string
		}{
			{workbenchPlane, "wb_plane", "平面"},
			{workbenchAnimation, "wb_animation", "动画"},
			{workbenchModel, "wb_model", "3D"},
			{workbenchRedBlack, "wb_red_black", "红黑树样片"},
		} {
			if workbenchTextButton(c, tab.key, tab.label, a.workbenchMode == tab.mode, pal).Clicked() {
				a.selectWorkbenchMode(tab.mode)
			}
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
	a.workbenchMode = mode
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
}

func (a *App) openWorkbenchWeb() {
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
	if a.workbenchMode == workbenchRedBlack {
		ui.Column(c).FillWidth().Padding(8, 16, 10+bottom, 16).Gap(8).Children(func() {
			ui.Text(c, "DeepSeek 编排 · Manim 渲染 · 可离线观看").FontSize(FontMeta).TextColor(pal.InkSecondary)
			a.renderTryRedBlack(c, pal)
		})
		return
	}
	message := "Excalidraw · 草稿存在本机，重要作品请从菜单导出。"
	if a.workbenchMode == workbenchModel {
		message = "混元生 3D 尚未接入，当前只能预览内置样例。"
	}
	ui.Text(c, message).Padding(8, 16, 10+bottom, 16).FontSize(FontMeta).TextColor(pal.InkSecondary)
}

func (a *App) renderRedBlackPresentation(c *ui.Context, pal SurfacePalette, top, right, bottom, left float32) {
	ui.Column(c).Fill().Padding(top, right, bottom, left).Children(func() {
		a.renderWorkbenchWebPane(c, pal)
		ui.Row(c).FillWidth().Padding(4, 12, 4, 12).Gap(8).AlignItems(ui.Center).Children(func() {
			if workbenchTextButton(c, "wb_exit_red_black", "返回动画", false, pal).Clicked() {
				a.selectWorkbenchMode(workbenchAnimation)
			}
			ui.Box(c).Grow(1)
			a.renderTryRedBlack(c, pal)
		})
	})
}

func (a *App) renderTryRedBlack(c *ui.Context, pal SurfacePalette) {
	if workbenchTextButton(c, "wb_try_red_black", "试做插入动画", true, pal).Disabled(a.WorkbenchBusy).Clicked() {
		a.selectWorkbenchMode(workbenchAnimation)
		a.newWorkbenchAnimation()
		a.WorkbenchDraft = redBlackSamplePrompt
	}
}
