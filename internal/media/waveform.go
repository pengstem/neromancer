package media

import (
	"os"
	"time"

	"github.com/egoist/mygo/audio"
)

// Waveform summarizes the samples and duration of an original recording.
type Waveform struct {
	Bars     []float32
	Duration time.Duration
}

// ReadWaveform reads the recording through a decoder independent of playback.
func ReadWaveform(path string) (Waveform, error) {
	file, err := os.Open(path)
	if err != nil {
		return Waveform{}, err
	}
	defer file.Close()
	decoder, _, err := audio.NewDecoder(file)
	if err != nil {
		return Waveform{}, err
	}
	const barCount = 24
	framesPerPeak := max(1, int((decoder.Len()-1)/barCount+1))
	if decoder.Len() < 0 {
		framesPerPeak = max(1, decoder.SampleRate()/barCount)
	}
	peaks, frames, err := audio.ReadPeaks(decoder, framesPerPeak)
	if err != nil || frames == 0 {
		return Waveform{}, err
	}
	bars := make([]float32, min(barCount, len(peaks)))
	for i := range bars {
		for _, peak := range peaks[i*len(peaks)/len(bars) : (i+1)*len(peaks)/len(bars)] {
			bars[i] = max(bars[i], -peak.Min, peak.Max)
		}
	}
	return Waveform{Bars: bars, Duration: time.Duration(float64(frames) / float64(decoder.SampleRate()) * float64(time.Second))}, nil
}
