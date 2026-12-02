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

func TestEvidenceAudioWaveformAndTouchSeek(t *testing.T) {
	app, cleanup := newAuditTestApp(t)
	t.Cleanup(cleanup)
	t.Cleanup(app.Deps.Media.StopAudio)

	const sampleRate = 16000
	samples := make([]float32, 12*sampleRate)
	for i := len(samples) / 2; i < len(samples); i += 16 {
		samples[i] = -0.75
	}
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
	waveform := app.evidenceWaveforms[path]
	if len(waveform.Bars) != 24 || waveform.Duration != 12*time.Second {
		t.Fatalf("unexpected waveform summary: %+v", waveform)
	}
	for i, peak := range waveform.Bars {
		if (i < 12 && peak != 0) || (i >= 12 && peak < 0.74) {
			t.Fatalf("bar %d does not reflect the recorded samples: %f", i, peak)
		}
	}

	seek := func(fraction float32) {
		x := waveformRect.X + waveformRect.W*fraction
		y := waveformRect.Y + waveformRect.H/2
		tt.FingerDown(x, y)
		tt.FingerUp(x, y)
	}
	seek(0.75)
	waitFor("touch did not start playback at the selected position", func() bool {
		position, playing := app.Deps.Media.PlaybackProgress(path)
		return playing && app.BannerPlayback && position >= 0.72 && position <= 0.85
	})

	seek(0.25)
	waitFor("touch did not seek the playing recording", func() bool {
		position, playing := app.Deps.Media.PlaybackProgress(path)
		return playing && position >= 0.23 && position <= 0.35
	})
	if err := tt.Click("停止播放"); err != nil {
		t.Fatal(err)
	}
	if app.Deps.Media.IsPlaying() || app.BannerPlayback {
		t.Fatal("stopping playback should also clear its banner")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, recording.Bytes()) {
		t.Fatalf("original recording changed: %v", err)
	}
}
