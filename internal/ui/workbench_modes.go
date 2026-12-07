package ui

import (
	"net/url"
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
	workbenchBezier
	workbenchSavedVideo
)

func (mode workbenchMode) isVideo() bool {
	return mode == workbenchRedBlack || mode == workbenchBezier || mode == workbenchSavedVideo
}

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
		tabs.List.FillWidth().Padding(4).Gap(4).Radius(14).Background(pal.Card).Children(func() {
			for i, item := range tools {
				fg, bg, weight := pal.InkSecondary, pal.Card, 500
				if a.workbenchTab == i {
					fg, bg, weight = ColorVermilion, ColorDangerSoft, 700
				}
				tabs.Tab(i).Label(item.label).Grow(1).MinWidth(0).Height(40).Radius(10).Background(bg).Center().Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, item.icon).Size(17, 17).TextColor(fg)
						ui.Text(c, item.label).FontSize(FontBody).FontWeight(weight).TextColor(fg)
					})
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
	if a.workbenchMode == workbenchSavedVideo {
		a.manimVideo.cancelRender()
	}
	a.closeWorkbenchWeb()
	a.releaseWorkbenchVideo()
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
	if a.workbenchMode == workbenchPlane {
		a.cancelPlaneDiagram()
		a.closePlaneReview()
	}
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
	// The Android app protocol cannot follow FileServer's /index.html redirect.
	src := workbenchToolURL(a.workbenchMode, phonePlaneReview)
	if a.workbenchMode.isVideo() {
		src = "/samples/red-black-tree.html"
		query := url.Values{}
		if a.workbenchMode == workbenchBezier {
			query.Set("sample", "bezier")
		}
		if a.workbenchMode == workbenchSavedVideo {
			if a.workbenchClip == "" {
				return
			}
			query.Set("clip", a.workbenchClip)
		}
		if resume {
			query.Set("resume", "1")
		}
		if len(query) > 0 {
			src += "?" + query.Encode()
		}
	}
	view, err := a.MainWin.NewWebView(mygo.WebViewOptions{
		URL:  src,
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

func workbenchToolURL(mode workbenchMode, phone bool) string {
	if mode == workbenchModel {
		return "/#model"
	}
	if mode == workbenchPlane && phone {
		return "/#review"
	}
	return "/#sketch"
}

func (a *App) renderWorkbenchWeb(c *ui.Context, pal SurfacePalette, bottom float32) {
	a.renderWorkbenchWebPane(c, pal)
	if a.workbenchMode == workbenchPlane {
		if phonePlaneReview {
			a.renderPlaneReview(c, pal)
		} else {
			a.renderPlaneComposer(c, pal, false)
		}
		return
	}
	ui.Text(c, "混元生 3D 尚未接入，当前只能预览内置样例。").
		Padding(8, 16, 10+bottom, 16).FontSize(FontMeta).TextColor(pal.InkSecondary)
}
