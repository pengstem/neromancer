package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
)

func TestManimKeepsVideoForExactLesson(t *testing.T) {
	version, title, err := versionFromPrompt("排列", 1)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	service := &ManimService{dir: t.TempDir(), run: func(_ context.Context, dir string) error {
		calls++
		data, err := os.ReadFile(filepath.Join(dir, "lesson.json"))
		if err != nil {
			return err
		}
		var lesson manimLesson
		if err := json.Unmarshal(data, &lesson); err != nil || lesson.Title != title || len(lesson.Frames) != len(version.Frames) {
			t.Fatalf("unexpected render input: %s (%v)", data, err)
		}
		out := filepath.Join(dir, "media", "videos", "scene", "480p15")
		if err := os.MkdirAll(out, 0o700); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(out, "lesson.mp4"), []byte("test video"), 0o600)
	}}
	ctx := context.Background()
	first, err := service.Render(ctx, title, version)
	if err != nil {
		t.Fatal(err)
	}
	cached, err := service.Render(ctx, title, version)
	if err != nil || cached != first || calls != 1 {
		t.Fatalf("expected cache hit: %q %v, calls=%d", cached, err, calls)
	}
	next := reviseVersion(version, "改成字母", 2)
	second, err := service.Render(ctx, title, next)
	if err != nil || second == first || calls != 2 || !isManimVideo(first) {
		t.Fatalf("revised video should not replace the original: %q %v, calls=%d", second, err, calls)
	}
}

func TestManimCancelAndRejectSketch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	s := &ManimService{dir: t.TempDir(), run: func(context.Context, string) error {
		cancel()
		return context.Canceled
	}}
	if _, err := s.Render(ctx, "花瓶", domain.VisualVersion{Kind: domain.VisualSketch}); !errors.Is(err, ErrManimLesson) {
		t.Fatalf("expected unsupported lesson, got %v", err)
	}
	if _, err := s.Render(ctx, "排列", domain.VisualVersion{Kind: domain.VisualLesson, Frames: permuteFrames([]string{"1", "2", "3"})}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	files, err := os.ReadDir(s.dir)
	if err != nil || len(files) != 0 {
		t.Fatalf("unexpected files after cancellation: %v (%v)", files, err)
	}
}

func TestManimRejectsInvalidStoryboardBeforeStarting(t *testing.T) {
	board := storyboardFixture(t)
	board.Frames[0].Items[0].Kind = "python"
	s := &ManimService{dir: t.TempDir(), run: func(context.Context, string) error {
		t.Fatal("a malformed storyboard reached the renderer")
		return nil
	}}
	v := domain.VisualVersion{Kind: domain.VisualLesson, Storyboard: &board}
	if _, err := s.Render(context.Background(), "", v); !errors.Is(err, ErrManimLesson) {
		t.Fatalf("invalid storyboard render = %v", err)
	}
}

func TestManimRendersRealStoryboardMP4(t *testing.T) {
	exe := os.Getenv("NEROMANCER_TEST_MANIM")
	if exe == "" {
		t.Skip("set NEROMANCER_TEST_MANIM to run the real renderer")
	}
	board := storyboardFixture(t)
	s := NewManimService(t.TempDir(), exe)
	ctx, stop := context.WithTimeout(context.Background(), time.Minute)
	defer stop()
	v := domain.VisualVersion{Kind: domain.VisualLesson, Storyboard: &board}
	path, err := s.Render(ctx, "", v)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) < 1024 || !bytes.Equal(data[4:8], []byte("ftyp")) {
		t.Fatalf("not an MP4: bytes=%d, error=%v", len(data), err)
	}
	if cached, err := s.Render(ctx, "", v); err != nil || cached != path {
		t.Fatalf("expected cached storyboard video: %q, %v", cached, err)
	}
}

func TestManimRendersRealMP4(t *testing.T) {
	exe := os.Getenv("NEROMANCER_TEST_MANIM")
	if exe == "" {
		t.Skip("set NEROMANCER_TEST_MANIM to a Manim executable to run real renders")
	}
	s := NewManimService(t.TempDir(), exe)
	for _, text := range []string{"排列", "空洞卷积"} {
		t.Run(text, func(t *testing.T) {
			v, title, err := versionFromPrompt(text, 1)
			if err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithTimeout(context.Background(), time.Minute)
			defer stop()
			path, err := s.Render(ctx, title, v)
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(path)
			if err != nil || len(data) < 1024 || !bytes.Equal(data[4:8], []byte("ftyp")) {
				t.Fatalf("not an MP4: bytes=%d, error=%v", len(data), err)
			}
		})
	}
}
