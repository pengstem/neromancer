package ui

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/media"
)

func (a *App) evidenceWaveform(path string) media.Waveform {
	if path == "" {
		return media.Waveform{}
	}
	waveform, cached := a.evidenceWaveforms[path]
	if !cached {
		a.evidenceWaveforms[path] = media.Waveform{}
		go func() {
			waveform, err := media.ReadWaveform(path)
			if err == nil && len(waveform.Bars) > 0 {
				a.Dispatch(func() { a.evidenceWaveforms[path] = waveform })
			}
		}()
	}
	return waveform
}

func (a *App) playEvidenceAudio(path string, fraction float64) {
	if a.cancelAudioPlayback != nil {
		a.cancelAudioPlayback()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelAudioPlayback = cancel
	go func() {
		err := a.Deps.Media.PlayAudio(ctx, path, fraction)
		a.Dispatch(func() {
			if ctx.Err() != nil {
				return
			}
			cancel()
			a.cancelAudioPlayback = nil
			if err != nil {
				a.setErrorBanner(err.Error())
			} else if a.Deps.Media.IsPlaying() {
				a.setBanner(playbackBannerText)
			} else {
				a.finishPlaybackBanner()
			}
		})
	}()
}

func (a *App) renderEvidenceAudio(c *ui.Context, pal SurfacePalette, item domain.RawEvidence) {
	path := strings.TrimSpace(item.AudioPath)
	waveform := a.evidenceWaveform(path)
	ui.Row(c).FillWidth().Gap(10).Padding(8, 10).Radius(RadiusControl).
		Background(pal.SoftPanel).Border(1, pal.Border.Alpha(0.65)).AlignItems(ui.Center).
		Children(func() {
			manager := a.Deps.Media
			var progress float64
			var playing bool
			if manager != nil {
				progress, playing = manager.PlaybackProgress(path)
			}
			playLabel, playIcon := "播放原声", IconPlay
			if playing {
				playLabel, playIcon = "停止播放", IconStop
			}
			if PillAction(c, "play_"+item.ID, playIcon, playLabel, false).Shrink(0).Disabled(manager == nil).Clicked() {
				if playing {
					a.dismissBanner()
				} else {
					a.playEvidenceAudio(path, 0)
				}
			}

			duration := waveform.Duration
			if duration > 0 && manager != nil {
				seconds := duration.Seconds()
				position := progress * seconds
				seek := ui.SliderBase(c.Key("waveform_"+item.ID), &position, 0, seconds).
					Label("录音播放位置").Grow(1).Height(44).MinWidth(60).
					Draw(func(p *ui.Painter, r ui.Rect) {
						drawEvidenceWaveform(p, r, waveform.Bars, float32(position/seconds), playing, pal.Accent)
					})
				// Playback advances while a finger is down. Only seek when the
				// finger picks a new position, even on animation frames.
				lastSeek := ui.Local(seek, "lastSeek", func() float64 { return -1 })
				if seek.Changed() && position != *lastSeek {
					*lastSeek = position
					a.playEvidenceAudio(path, position/seconds)
				}
				if !seek.Pressed() {
					*lastSeek = -1
				}
				if playing {
					c.AnimationFrame()
				}
			} else {
				ui.Box(c).Grow(1).MinWidth(60)
				duration = time.Duration(item.DurationMs) * time.Millisecond
			}
			if duration > 0 {
				ui.Textf(c, "%.1fs", duration.Seconds()).FontSize(FontCaption).FontWeight(500).TextColor(pal.InkMuted).Shrink(0)
			}
		})
}

func drawEvidenceWaveform(p *ui.Painter, r ui.Rect, bars []float32, progress float32, playing bool, accent ui.Color) {
	step := r.W / float32(len(bars))
	barW := min(3.5, step*0.58)
	cy := r.Y + r.H/2
	for i, peak := range bars {
		barH := max(2, min(26, r.H)*peak)
		center := (float32(i) + 0.5) * step
		color := accent.Alpha(0.78)
		if playing && center > progress*r.W {
			color = accent.Alpha(0.34)
		}
		p.Fill(ui.Rect{X: r.X + center - barW/2, Y: cy - barH/2, W: barW, H: barH}, color, barW/2)
	}
}
