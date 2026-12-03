package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

// CaptureLaunchFromURL reports whether rawURL asks to start a capture, and
// which editor to open: 0 voice, 1 text, 2 image. A bare capture link opens
// text.
func CaptureLaunchFromURL(rawURL string) (modality int, ok bool) {
	u := strings.ToLower(strings.TrimSpace(rawURL))
	if !strings.Contains(u, "capture") {
		return 0, false
	}
	switch {
	case strings.Contains(u, "voice"), strings.Contains(u, "audio"), strings.Contains(u, "mic"):
		return 0, true
	case strings.Contains(u, "image"), strings.Contains(u, "photo"), strings.Contains(u, "camera"):
		return 2, true
	default:
		return 1, true
	}
}

// OpenQuickCapture brings the app forward and opens the requested capture editor.
// Modality is 0 for voice, 1 for text, or 2 for an image.
func (a *App) OpenQuickCapture(modality int) {
	if modality < 0 || modality > 2 {
		modality = 1
	}
	a.SettingsModalOpen = false
	a.DetailSheetOpen = false
	a.ShareModalOpen = false
	a.EvidenceModalOpen = false
	a.ActiveSpace = SpaceDashboard
	a.openCaptureModal(modality, ui.Rect{})
	if a.MainWin != nil && !a.MainWin.IsDestroyed() {
		a.MainWin.Show()
		a.MainWin.Focus()
		a.MainWin.Invalidate()
	}
}
