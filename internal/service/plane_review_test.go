package service

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/store"
)

const testPlaneScene = `{"type":"excalidraw","version":2,"elements":[{"id":"shape1","type":"rectangle"}],"appState":{},"files":{}}`

func TestPlaneNotesKeepOriginalAndOnlyTranscribeOnRequest(t *testing.T) {
	dir := t.TempDir()
	vault := filepath.Join(dir, "vault.json")
	st, err := store.Open(vault)
	if err != nil {
		t.Fatal(err)
	}
	// The fixture service sees precisely the selected file, not the sketch,
	// the user's text or any other recording.
	clip := append([]byte("RIFF"), bytes.Repeat([]byte{55}, 300)...)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/tools/asr" {
			t.Errorf("unexpected ASR route: %s %s", r.Method, r.URL.Path)
		}
		mr, err := r.MultipartReader()
		if err != nil {
			t.Error(err)
			return
		}
		part, err := mr.NextPart()
		if err != nil {
			t.Error(err)
			return
		}
		got, err := io.ReadAll(part)
		if err != nil || part.FormName() != "file" || !bytes.Equal(got, clip) {
			t.Error("wrong file sent for transcription")
		}
		if _, err := mr.NextPart(); err != io.EOF {
			t.Error("unexpected extra ASR data")
		}
		_, _ = io.WriteString(w, `{"text":"补一个没有的分支"}`)
	}))
	defer server.Close()
	client := ai.NewClient(server.URL, "test-key", "test-model")
	svc := NewPlaneReviewService(st, client, dir)
	path := filepath.Join(dir, "raw.wav")
	if err := os.WriteFile(path, clip, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddNote("  ", "", 0); !errors.Is(err, ErrEmptyPlaneNote) {
		t.Fatalf("empty note: %v", err)
	}
	if err := svc.AddNote("建议保留颜色", "", 0); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddNote("第二步", path, 2600); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 0 {
		t.Fatal("saving feedback must be offline")
	}
	original := svc.Notes()[1]
	if err := svc.TranscribeNote(t.Context(), original.ID); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 1 {
		t.Fatalf("ASR requests: %d", requests.Load())
	}
	reopened, err := store.Open(vault)
	if err != nil {
		t.Fatal(err)
	}
	notes := reopened.PlaneNotes()
	if len(notes) != 2 || notes[0].Text != "建议保留颜色" || notes[1].Transcript != "补一个没有的分支" {
		t.Fatalf("note or transcript did not survive reopen: %+v", notes)
	}
	got := notes[1]
	if !got.CreatedAt.Equal(original.CreatedAt) {
		t.Fatal("transcription changed the capture time")
	}
	got.Transcript, got.CreatedAt = "", original.CreatedAt
	if got != original {
		t.Fatalf("transcription changed the original: %+v", got)
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, clip) {
		t.Fatal("raw recording changed")
	}
}

func TestPlaneExportKeepsEditableSceneAndAttachesFeedbackOnlyOnRequest(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	svc := NewPlaneReviewService(st, nil, dir)
	audio := strings.Repeat("audio fixture", 10)
	path := filepath.Join(dir, "recording.wav")
	if err := os.WriteFile(path, []byte(audio), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := svc.AddNote("箭头这里需要改", path, 4200); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Export(t.Context(), `{"elements":[]}`, false); err == nil {
		t.Fatal("invalid scene was accepted")
	}
	file, err := svc.Export(t.Context(), testPlaneScene, false)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(file.Path); filepath.Ext(file.Name) != ".excalidraw" || string(data) != testPlaneScene {
		t.Fatal("plain export should contain the unchanged scene and nothing else")
	}
	withNotes, err := svc.Export(t.Context(), testPlaneScene, true)
	if err != nil || filepath.Ext(withNotes.Name) != ".zip" {
		t.Fatalf("bundle: %+v, %v", withNotes, err)
	}
	r, err := zip.OpenReader(withNotes.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != 3 {
		t.Fatalf("want diagram, text notes and audio; got %d entries", len(r.File))
	}
	for _, f := range r.File {
		data, err := readPlaneBundleEntry(f)
		if err != nil {
			t.Fatal(err)
		}
		switch filepath.Ext(f.Name) {
		case ".excalidraw":
			if data != testPlaneScene {
				t.Fatal("bundle modified the original scene")
			}
		case ".txt":
			if !strings.Contains(data, "箭头这里需要改") || !strings.Contains(data, "录音-01.wav") || strings.Contains(data, path) {
				t.Fatal("invalid feedback attachment")
			}
		case ".wav":
			if data != audio {
				t.Fatal("bundle modified the original audio")
			}
		default:
			t.Fatalf("unexpected entry %q", f.Name)
		}
	}
}

func readPlaneBundleEntry(f *zip.File) (string, error) {
	r, err := f.Open()
	if err != nil {
		return "", err
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	return string(b), err
}
