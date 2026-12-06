package service

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pengstem/neromancer/internal/animationvideo"
	"github.com/pengstem/neromancer/internal/domain"
)

//go:embed manim_scene.py
var manimScene []byte

//go:embed manim_storyboard.py
var manimStoryboardScene []byte

var (
	ErrManimUnavailable = errors.New("这台设备还不能用 Manim 渲染")
	ErrManimMissing     = errors.New("没找到 Manim，请先安装并配置路径")
	ErrManimLesson      = errors.New("这份讲解还不能渲染成视频")
)

type ManimService struct {
	dir     string
	run     func(ctx context.Context, dir string) error
	android bool
}

// NewAnimationVideoService uses the system encoder on Android and Manim on desktop.
func NewAnimationVideoService(dir, executable string) *ManimService {
	if runtime.GOOS == "android" {
		return &ManimService{dir: dir, run: animationvideo.Render, android: true}
	}
	return NewManimService(dir, executable)
}

func NewManimService(dir, executable string) *ManimService {
	switch runtime.GOOS {
	case "linux", "darwin", "windows":
	default:
		return nil
	}
	if executable == "" {
		executable = "manim"
	}
	return &ManimService{dir: dir, run: func(ctx context.Context, dir string) error {
		name, err := exec.LookPath(executable)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrManimMissing, err)
		}
		name, err = filepath.Abs(name)
		if err != nil {
			return err
		}
		cmd := exec.CommandContext(ctx, name, "render", "-ql", "--format", "mp4", "--disable_caching",
			"--progress_bar", "none", "-v", "ERROR", "--media_dir", "media", "-o", "lesson",
			"scene.py", "WorkbenchLesson")
		cmd.Dir = dir
		// Manim does not need the app's environment (which may contain API keys).
		for _, entry := range cmd.Environ() {
			key, _, _ := strings.Cut(entry, "=")
			key = strings.ToUpper(key)
			if strings.HasPrefix(key, "DEEPSEEK_") || strings.HasPrefix(key, "NEROMANCER_") {
				continue
			}
			cmd.Env = append(cmd.Env, entry)
		}
		_, err = cmd.Output()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return fmt.Errorf("Manim: %w: %s", err, exit.Stderr)
		}
		return err
	}}
}

type manimLesson struct {
	Title  string               `json:"title"`
	Frames []domain.LessonFrame `json:"frames"`
}

type manimStoryboard struct {
	Storyboard   *domain.Storyboard           `json:"storyboard"`
	Width        int                          `json:"width"`
	Height       int                          `json:"height"`
	TransitionMS int64                        `json:"transition_ms"`
	Palette      map[domain.StoryColor]string `json:"palette"`
}

func manimInput(title string, version domain.VisualVersion) ([]byte, []byte, error) {
	if version.Kind != domain.VisualLesson {
		return nil, nil, ErrManimLesson
	}
	if story := version.Storyboard; story != nil {
		if err := story.Validate(); err != nil {
			return nil, nil, fmt.Errorf("%w: %v", ErrManimLesson, err)
		}
		palette := make(map[domain.StoryColor]string)
		for _, frame := range story.Frames {
			for _, item := range frame.Items {
				palette[item.Color] = item.Color.Hex()
			}
		}
		payload, err := json.Marshal(manimStoryboard{
			Storyboard: story, Width: domain.StoryboardWidth, Height: domain.StoryboardHeight,
			TransitionMS: domain.StoryboardTransition.Milliseconds(), Palette: palette,
		})
		return manimStoryboardScene, payload, err
	}
	if !validManimLesson(title, version.Frames) {
		return nil, nil, ErrManimLesson
	}
	payload, err := json.Marshal(manimLesson{Title: title, Frames: version.Frames})
	return manimScene, payload, err
}

// Render turns a saved lesson version into a local MP4. Text is passed as data,
// not code. A canceled or failed render never becomes a cached video.
func (s *ManimService) Render(ctx context.Context, title string, version domain.VisualVersion) (string, error) {
	if s == nil {
		return "", ErrManimUnavailable
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	scene, payload, err := manimInput(title, version)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	if s.android {
		hash.Write([]byte("android-h264-v1"))
	} else {
		hash.Write(scene)
	}
	hash.Write(payload)
	dir, err := filepath.Abs(s.dir)
	if err != nil {
		return "", err
	}
	target := filepath.Join(dir, hex.EncodeToString(hash.Sum(nil))+".mp4")
	if isManimVideo(target) {
		return target, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	work, err := os.MkdirTemp(dir, "render-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	if !s.android {
		if err := os.WriteFile(filepath.Join(work, "scene.py"), scene, 0o600); err != nil {
			return "", err
		}
	}
	if err := os.WriteFile(filepath.Join(work, "lesson.json"), payload, 0o600); err != nil {
		return "", err
	}
	if err := s.run(ctx, work); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	video := filepath.Join(work, "media", "videos", "scene", "480p15", "lesson.mp4")
	if s.android {
		video = filepath.Join(work, "video.mp4")
	}
	if !isManimVideo(video) {
		return "", errors.New("Manim 没有输出 MP4")
	}
	if err := os.Rename(video, target); err != nil && !isManimVideo(target) {
		return "", err
	}
	return target, nil
}

func isManimVideo(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func validManimLesson(title string, frames []domain.LessonFrame) bool {
	if len(title) == 0 || len(title) > 512 || len(frames) == 0 || len(frames) > 32 {
		return false
	}
	grid := frames[0].Grid
	if grid < 0 || grid > 10 {
		return false
	}
	var items map[string]bool
	for _, frame := range frames {
		if frame.Grid != grid || len(frame.Caption) > 768 {
			return false
		}
		if grid > 0 {
			for _, i := range frame.On {
				if i < 0 || i >= grid*grid {
					return false
				}
			}
			continue
		}
		seen := make(map[string]bool)
		for _, row := range [][]string{frame.Path, frame.Left} {
			for _, item := range row {
				if len(item) == 0 || len(item) > 16 || seen[item] || (items != nil && !items[item]) {
					return false
				}
				seen[item] = true
			}
		}
		if len(seen) == 0 || len(seen) > 6 || (items != nil && len(seen) != len(items)) {
			return false
		}
		items = seen
	}
	return true
}
