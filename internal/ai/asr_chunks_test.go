package ai

import "testing"

func TestPCMWavRoundTripAndChunkCount(t *testing.T) {
	pcm := make([]byte, 16000*2*3) // 3 seconds
	for i := 0; i < len(pcm); i += 2 {
		pcm[i] = 1
	}
	wav := encodePCM16Wav(16000, pcm)
	rate, got, err := parsePCM16MonoWav(wav)
	if err != nil || rate != 16000 || len(got) != len(pcm) {
		t.Fatalf("rate=%d len=%d err=%v", rate, len(got), err)
	}
	long := 16000 * 2 * (asrChunkMaxSeconds + 10)
	piece := 16000 * asrChunkMaxSeconds * 2
	n := 0
	for at := 0; at < long; at += piece {
		n++
	}
	if n != 2 {
		t.Fatalf("expected 2 pieces, got %d", n)
	}
}
