package ui

import (
	"runtime"

	"github.com/egoist/mygo"
)

func handheldWorkbench() bool {
	return runtime.GOOS == "android" || runtime.GOOS == "ios"
}

func (a *App) workbenchWantsLandscape() bool {
	return a.WorkbenchOpen && a.WorkbenchFull
}

func (a *App) syncWorkbenchOrientation() {
	if !handheldWorkbench() || a.MainWin == nil {
		return
	}
	landscape := a.workbenchWantsLandscape()
	if landscape == a.workbenchLandscapeLocked {
		return
	}
	a.workbenchLandscapeLocked = landscape
	if landscape {
		mygo.SetOrientations(mygo.OrientationLandscape)
	} else {
		mygo.SetOrientations(mygo.OrientationPortrait)
	}
}

func (a *App) toggleWorkbenchPlayback() {
	wasPlaying := a.WorkbenchPlaying
	a.pauseWorkbench()
	a.WorkbenchPlaying = !wasPlaying
}

func (a *App) exitWorkbenchPresentation() {
	a.WorkbenchFull = false
	a.pauseWorkbench()
}
