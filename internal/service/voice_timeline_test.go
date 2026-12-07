package service

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/media"
	"github.com/pengstem/neromancer/internal/store"
)

func TestVoiceCaptureSavesBeforeTranscribingForTimeline(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "vault.json")
	st, err := store.Open(vaultPath)
	if err != nil {
		t.Fatal(err)
	}
	mm := media.NewManager(filepath.Join(dir, "audio"), filepath.Join(dir, "images"))
	src := filepath.Join(dir, "long.wav")
	wav := silentRecording(121)
	if err := os.WriteFile(src, wav, 0o600); err != nil {
		t.Fatal(err)
	}

	var asrCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/tools/asr":
			switch asrCalls.Add(1) {
			case 1:
				http.Error(w, "暂时转写不了", http.StatusServiceUnavailable)
			case 2:
				_, _ = w.Write([]byte(`{"text":"第一次面试有点紧张。"}`))
			case 3:
				_, _ = w.Write([]byte(`{"text":"后来回答顺多了。"}`))
			default:
				t.Error("unexpected extra transcription")
				http.Error(w, "unexpected call", http.StatusBadRequest)
			}
		case "/v1/chat/completions":
			segments := `{"segments":[{"text":"第一次面试有点紧张。","event_name":"面试","title":"开头有点紧张"},{"text":"后来回答顺多了。","event_name":"面试","title":"回答顺多了"}]}`
			payload, _ := json.Marshal(segments)
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":` + string(payload) + `}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	aiClient := ai.NewClient(srv.URL, "sk-test", "deepseek-chat")
	capture := NewCaptureService(st, aiClient, mm)
	timeline := NewTimelineService(st, aiClient)
	out, err := capture.CaptureQuick(context.Background(), QuickCaptureInput{
		Modality:     "voice",
		AudioSrcPath: src,
		Scene:        domain.SceneContext{Location: "家"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if asrCalls.Load() != 0 {
		t.Fatal("local capture made a transcription request")
	}
	if _, err := timeline.Place(context.Background(), out.Evidence); err == nil {
		t.Fatal("expected the first transcription to fail")
	}
	reopened, err := store.Open(vaultPath)
	if err != nil {
		t.Fatal(err)
	}
	original, err := reopened.GetEvidence(out.Evidence.ID)
	if err != nil || original.AudioPath == "" || original.RawText != "" || original.Scene.Location != "家" {
		t.Fatalf("original evidence after ASR failure: %+v, err=%v", original, err)
	}

	cards, err := timeline.Place(context.Background(), out.Evidence)
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 2 || cards[0].EvidenceID != original.ID || cards[1].EvidenceID != original.ID ||
		cards[1].ChunkStartMs <= 0 || cards[1].AxisID != cards[0].AxisID {
		t.Fatalf("unexpected cards: %+v", cards)
	}
	saved, err := st.GetEvidence(original.ID)
	if err != nil || saved.RawText != "第一次面试有点紧张。\n后来回答顺多了。" ||
		saved.AudioPath != original.AudioPath || saved.Scene != original.Scene ||
		!saved.CapturedAt.Equal(original.CapturedAt) || saved.DurationMs != 121000 {
		t.Fatalf("unexpected evidence after transcription: %+v, err=%v", saved, err)
	}
	audio, err := os.ReadFile(saved.AudioPath)
	if err != nil || !bytes.Equal(audio, wav) {
		t.Fatalf("original audio was changed: %v", err)
	}
}

func silentRecording(seconds int) []byte {
	const rate = 16000
	const sampleBytes = 2
	size := seconds * rate * sampleBytes
	data := make([]byte, 44+size)
	copy(data, "RIFF")
	binary.LittleEndian.PutUint32(data[4:], uint32(36+size))
	copy(data[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(data[16:], 16)
	binary.LittleEndian.PutUint16(data[20:], 1) // PCM
	binary.LittleEndian.PutUint16(data[22:], 1) // Mono
	binary.LittleEndian.PutUint32(data[24:], rate)
	binary.LittleEndian.PutUint32(data[28:], rate*sampleBytes)
	binary.LittleEndian.PutUint16(data[32:], sampleBytes)
	binary.LittleEndian.PutUint16(data[34:], sampleBytes*8)
	copy(data[36:], "data")
	binary.LittleEndian.PutUint32(data[40:], uint32(size))
	return data
}
