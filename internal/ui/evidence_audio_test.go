package ui

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
)

func TestEvidenceAudioTouchSeek(t *testing.T) {
	app, cleanup := newAuditTestApp(t)
	t.Cleanup(cleanup)
	t.Cleanup(app.Deps.Media.StopAudio)

	const sampleRate = 16000
	samples := make([]float32, 12*sampleRate)
	var recording bytes.Buffer
	if err := audio.NewSound(sampleRate, 1, samples).WriteWAV(&recording); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "original.wav")
	if err := os.WriteFile(path, recording.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	evidence := domain.RawEvidence{ID: "waveform_test", NodeID: "orb_tulip", Modality: "voice", AudioPath: path}
	if err := app.Deps.Store.AddRawEvidence(evidence); err != nil {
		t.Fatal(err)
	}
	app.SelectNode(evidence.NodeID)
	app.FocusEvidenceID = evidence.ID
	app.EvidenceModalOpen = true
	tt := newFastTester(app.RootView, 412, 892)

	waitFor := func(message string, condition func() bool) {
		t.Helper()
		for deadline := time.Now().Add(2 * time.Second); time.Now().Before(deadline); {
			tt.Frame()
			if condition() {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal(message)
	}
	var waveformRect ui.Rect
	waitFor("recording waveform did not load", func() bool {
		var found bool
		waveformRect, found = tt.Find("录音播放位置")
		return found
	})
	seek := func(fraction float32) {
		x := waveformRect.X + waveformRect.W*fraction
		y := waveformRect.Y + waveformRect.H/2
		tt.FingerDown(x, y)
		tt.FingerUp(x, y)
	}
	seek(0.75)
	waitFor("touch did not start playback at the selected position", func() bool {
		position, playing := app.Deps.Media.PlaybackProgress(path)
		return playing && position >= 0.72 && position <= 0.85
	})

	seek(0.25)
	waitFor("touch did not seek the playing recording", func() bool {
		position, playing := app.Deps.Media.PlaybackProgress(path)
		return playing && position >= 0.23 && position <= 0.35
	})
}
