package service

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

const PlaneNoteLimit = 2000
const PlaneEditorURL = "https://excalidraw.com/"

var (
	ErrEmptyPlaneNote = errors.New("写一句，或者录一段语音。")
	ErrLongPlaneNote  = errors.New("批注最多写 2000 字。")
	ErrLongPlaneAudio = errors.New("转写只支持两分钟内的录音，原录音还在。")
	ErrEmptyPlaneASR  = errors.New("这次没听清，原录音还在。")
)

type PlaneReviewService struct {
	store     *store.Store
	ai        *ai.Client
	exportDir string
}

func NewPlaneReviewService(st *store.Store, client *ai.Client, exportDir string) *PlaneReviewService {
	return &PlaneReviewService{store: st, ai: client, exportDir: exportDir}
}

func (s *PlaneReviewService) Notes() []domain.PlaneNote {
	if s.store == nil {
		return nil
	}
	return s.store.PlaneNotes()
}

func (s *PlaneReviewService) AddNote(text, audioPath string, durationMS int) error {
	if s.store == nil {
		return errors.New("本机存储还没准备好")
	}
	text = strings.TrimSpace(text)
	if text == "" && audioPath == "" {
		return ErrEmptyPlaneNote
	}
	if utf8.RuneCountInString(text) > PlaneNoteLimit {
		return ErrLongPlaneNote
	}
	if audioPath != "" {
		if info, err := os.Stat(audioPath); err != nil || !info.Mode().IsRegular() || info.Size() <= 44 {
			return errors.New("没找到完整的录音")
		}
	}
	return s.store.AddPlaneNote(domain.PlaneNote{
		ID: rand.Text(), Text: text, AudioPath: audioPath, DurationMS: durationMS, CreatedAt: time.Now(),
	})
}

// TranscribeNote is an explicit action on one locally saved recording. The text
// is stored alongside the original and failures do not affect that recording.
func (s *PlaneReviewService) TranscribeNote(ctx context.Context, id string) error {
	if s.ai == nil || !s.ai.Configured() {
		return ai.ErrMissingAPIKey
	}
	for _, note := range s.Notes() {
		if note.ID != id || note.AudioPath == "" {
			continue
		}
		if note.DurationMS > 120_000 {
			return ErrLongPlaneAudio
		}
		result, err := s.ai.TranscribeAudio(ctx, note.AudioPath)
		if err != nil {
			return err
		}
		if result.Text == "" {
			return ErrEmptyPlaneASR
		}
		return s.store.SetPlaneTranscript(id, result.Text)
	}
	return store.ErrNotFound
}

type PlaneExport struct{ Path, Name string }

// Export writes only the normal Excalidraw document by default. When explicitly
// requested, the bundle keeps the document, text, and original recordings separate.
func (s *PlaneReviewService) Export(ctx context.Context, scene string, includeNotes bool) (PlaneExport, error) {
	var doc struct {
		Type     string            `json:"type"`
		Version  int               `json:"version"`
		Elements []json.RawMessage `json:"elements"`
	}
	if len(scene) > 16<<20 || json.Unmarshal([]byte(scene), &doc) != nil ||
		doc.Type != "excalidraw" || doc.Version != 2 || len(doc.Elements) == 0 {
		return PlaneExport{}, errors.New("不是一份可导出的草图")
	}
	if err := ctx.Err(); err != nil {
		return PlaneExport{}, err
	}
	root := filepath.Join(s.exportDir, "plane")
	if err := os.MkdirAll(root, 0o700); err != nil {
		return PlaneExport{}, err
	}
	// Keep the source available after Share returns: on mobile the receiving app
	// reads it only after the chooser has returned control to the system.
	dir, err := os.MkdirTemp(root, "copy-")
	if err != nil {
		return PlaneExport{}, err
	}
	base := "草图-" + time.Now().Format("20060102-150405")
	sceneName := base + ".excalidraw"
	name := sceneName
	var notes []domain.PlaneNote
	if includeNotes {
		notes = s.Notes()
	}
	if len(notes) > 0 {
		name = base + "-含批注.zip"
	}
	path := filepath.Join(dir, name)
	if len(notes) == 0 {
		err = os.WriteFile(path, []byte(scene), 0o600)
	} else {
		err = writePlaneBundle(ctx, path, sceneName, scene, notes)
	}
	if err != nil {
		_ = os.RemoveAll(dir)
		return PlaneExport{}, err
	}
	return PlaneExport{Path: path, Name: name}, nil
}

func writePlaneBundle(ctx context.Context, path, sceneName, scene string, notes []domain.PlaneNote) (err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	archive := zip.NewWriter(file)
	defer func() { err = errors.Join(err, archive.Close()) }()
	drawing, err := archive.Create(sceneName)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(drawing, scene); err != nil {
		return err
	}
	var text strings.Builder
	for i, note := range notes {
		if err := ctx.Err(); err != nil {
			return err
		}
		fmt.Fprintf(&text, "%d. %s\n", i+1, note.CreatedAt.Format("2006-01-02 15:04"))
		if note.Text != "" {
			fmt.Fprintln(&text, note.Text)
		}
		if note.AudioPath != "" {
			name := fmt.Sprintf("录音-%02d.wav", i+1)
			if err := appendPlaneAudio(archive, name, note.AudioPath); err != nil {
				return err
			}
			fmt.Fprintln(&text, name)
		}
		if note.Transcript != "" {
			fmt.Fprintln(&text, "转写："+note.Transcript)
		}
		fmt.Fprintln(&text)
	}
	comments, err := archive.Create("批注.txt")
	if err != nil {
		return err
	}
	_, err = io.WriteString(comments, text.String())
	return err
}

func appendPlaneAudio(archive *zip.Writer, name, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	entry, err := archive.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(entry, file)
	return err
}
