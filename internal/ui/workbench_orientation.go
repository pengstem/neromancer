package ui

import (
	"runtime"

	"github.com/egoist/mygo"
)

func handheldWorkbench() bool {
	return runtime.GOOS == "android" || runtime.GOOS == "ios"
}

func (a *App) workbenchWantsLandscape() bool {
	return a.WorkbenchOpen && (a.WorkbenchFull || a.workbenchMode == workbenchRedBlack)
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
		mygo.SetOrientations(mygo.OrientationAny)
	}
}

func (a *App) toggleWorkbenchPlayback(present bool) {
	wasPlaying := a.WorkbenchPlaying
	a.pauseWorkbench()
	a.WorkbenchPlaying = !wasPlaying
	if a.WorkbenchPlaying && present {
		a.WorkbenchFull = true
	}
}

func (a *App) exitWorkbenchPresentation() {
	a.WorkbenchFull = false
	a.pauseWorkbench()
}
