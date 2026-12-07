package ui

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

type planeReviewPanel uint8

const (
	planeReviewCanvas planeReviewPanel = iota
	planeReviewNotes
	planeReviewEdit
)

type planeReviewState struct {
	panel       planeReviewPanel
	busy        bool
	note        string
	notes       []domain.PlaneNote
	draft       string
	audioPath   string
	durationMS  int
	playingPath string
	recording   bool
	recordStart context.CancelFunc
	recordSince time.Time
	recordLimit *time.Timer
}

var (
	errPlaneEmpty   = errors.New("先生成一张图。")
	errPlaneLoading = errors.New("画布还没打开，等一下再试。")
)

func planeReadScript(forExport bool) string {
	return planeAppScript("hash === '#review'", `window.neroReadPlane?.(`+strconv.FormatBool(forExport)+`) ?? null`)
}

func readPlane(ctx context.Context, page *mygo.Page, forExport bool) (string, error) {
	value, err := page.EvalContext(ctx, planeReadScript(forExport))
	if err != nil {
		return "", errPlaneLoading
	}
	if value == false {
		return "", errPlaneEmpty
	}
	if !forExport && value == true {
		return "", nil
	}
	if scene, ok := value.(string); forExport && ok && scene != "" {
		return scene, nil
	}
	return "", errPlaneLoading
}

func (a *App) runPlaneReviewTask(timeout time.Duration, work func(context.Context) error, done func(error)) context.CancelFunc {
	s := &a.planeReview
	s.busy = true
	return a.runTaskAsync(timeout, work, func(err error) {
		s.busy = false
		done(err)
	})
}

func (a *App) openPlanePanel(panel planeReviewPanel) {
	s := &a.planeReview
	view := a.workbenchWeb
	if view == nil || s.busy || a.planeDiagram.stop != nil {
		return
	}
	s.note = ""
	var notes []domain.PlaneNote
	a.runPlaneReviewTask(10*time.Second, func(ctx context.Context) error {
		if _, err := readPlane(ctx, view.Page(), false); err != nil {
			return err
		}
		notes = a.Deps.Plane.Notes()
		return nil
	}, func(err error) {
		if a.workbenchWeb != view || !a.WorkbenchOpen {
			return
		}
		if err != nil {
			s.note = err.Error()
			return
		}
		s.notes, s.panel = notes, panel
	})
}

func (a *App) closePlaneReview() {
	s := &a.planeReview
	if m := a.Deps.Media; m != nil && s.playingPath != "" {
		if _, playing := m.PlaybackProgress(s.playingPath); playing {
			m.StopAudio()
		}
	}
	s.playingPath, s.panel, s.note = "", planeReviewCanvas, ""
	if s.recordStart != nil {
		s.recordStart()
		s.recordStart = nil
	}
	if s.recording {
		a.stopPlaneRecording()
	}
}

func (a *App) exportPlane(share, withNotes bool) {
	s := &a.planeReview
	view := a.workbenchWeb
	if view == nil || s.busy || a.planeDiagram.stop != nil {
		return
	}
	s.note = "正在准备文件…"
	saved := false
	a.runPlaneReviewTask(90*time.Second, func(ctx context.Context) error {
		scene, err := readPlane(ctx, view.Page(), true)
		if err != nil {
			return err
		}
		file, err := a.Deps.Plane.Export(ctx, scene, withNotes)
		if err != nil {
			return err
		}
		if share {
			return mygo.Share(mygo.ShareOptions{URL: service.PlaneEditorURL, Files: []string{file.Path}})
		}
		where, err := mygo.Dialog.SaveCopy(file.Path, file.Name)
		saved = where != "" && err == nil
		return err
	}, func(err error) {
		s.note = ""
		if a.workbenchWeb != view || !a.WorkbenchOpen {
			return
		}
		switch {
		case errors.Is(err, errPlaneEmpty), errors.Is(err, errPlaneLoading):
			s.note = err.Error()
		case err != nil && share:
			s.note = "没能分享。返回后可以先保存文件。"
		case err != nil:
			s.note = "文件没存下来，换个位置再试。"
		case saved:
			s.note = "已保存 Excalidraw 文件。"
		}
	})
}

func (a *App) savePlaneNote() {
	s := &a.planeReview
	if s.busy || s.recording {
		return
	}
	text, path, duration := s.draft, s.audioPath, s.durationMS
	s.note = ""
	var notes []domain.PlaneNote
	a.runPlaneReviewTask(10*time.Second, func(context.Context) error {
		if err := a.Deps.Plane.AddNote(text, path, duration); err != nil {
			return err
		}
		notes = a.Deps.Plane.Notes()
		return nil
	}, func(err error) {
		switch {
		case errors.Is(err, service.ErrEmptyPlaneNote), errors.Is(err, service.ErrLongPlaneNote):
			s.note = err.Error()
		case err != nil:
			s.note = "还没存下来，再点一次「记下」。"
		default:
			s.draft, s.audioPath, s.durationMS, s.notes = "", "", 0, notes
			s.note = "已记下。"
		}
	})
}

func (a *App) togglePlaneRecording() {
	s := &a.planeReview
	m := a.Deps.Media
	if s.busy || m == nil || s.panel != planeReviewNotes {
		return
	}
	if s.recording {
		a.stopPlaneRecording()
		return
	}
	if m.IsRecording() {
		s.note = "有一段录音还没结束。"
		return
	}
	if utf8.RuneCountInString(strings.TrimSpace(s.draft)) > service.PlaneNoteLimit {
		s.note = service.ErrLongPlaneNote.Error()
		return
	}
	m.StopAudio()
	s.playingPath, s.note = "", "正在打开麦克风…"
	s.recordStart = a.runPlaneReviewTask(2*time.Minute, func(ctx context.Context) error {
		_, err := m.StartRecordingContext(ctx)
		return err
	}, func(err error) {
		s.recordStart = nil
		if err != nil {
			if s.panel == planeReviewNotes {
				s.note = "录音没能开始，检查一下麦克风权限。"
			}
			return
		}
		s.recording = true
		if s.panel != planeReviewNotes {
			a.stopPlaneRecording()
			return
		}
		s.note = "正在录音…"
		started := time.Now()
		s.recordSince = started
		s.recordLimit = time.AfterFunc(118*time.Second, func() {
			a.Dispatch(func() {
				if s.recordSince == started && s.recording {
					a.stopPlaneRecording()
				}
			})
		})
	})
}

func (a *App) stopPlaneRecording() {
	s := &a.planeReview
	if !s.recording {
		return
	}
	if s.recordLimit != nil {
		s.recordLimit.Stop()
		s.recordLimit = nil
	}
	s.recording, s.note = false, "正在保存录音…"
	var path string
	var duration int
	a.runPlaneReviewTask(15*time.Second, func(context.Context) (err error) {
		path, duration, err = a.Deps.Media.StopRecording()
		return err
	}, func(err error) {
		if err != nil || path == "" {
			s.note = "没录到声音，可以再录一次。"
			return
		}
		s.audioPath, s.durationMS = path, duration
		a.savePlaneNote()
	})
}

func (a *App) playPlaneNote(path string) {
	s := &a.planeReview
	m := a.Deps.Media
	if s.busy || s.recording || path == "" || m == nil {
		return
	}
	if _, playing := m.PlaybackProgress(path); playing {
		m.StopAudio()
		s.playingPath = ""
		return
	}
	s.note = ""
	a.runPlaneReviewTask(10*time.Second, func(ctx context.Context) error { return m.PlayAudio(ctx, path, 0) }, func(err error) {
		if err != nil {
			s.note = "没能播放这条录音。"
		} else if s.panel != planeReviewNotes {
			if _, playing := m.PlaybackProgress(path); playing {
				m.StopAudio()
			}
		} else {
			s.playingPath = path
		}
	})
}

func (a *App) transcribePlaneNote(id string) {
	s := &a.planeReview
	if s.busy || s.recording {
		return
	}
	if a.Deps.AI == nil || !a.Deps.AI.Configured() {
		s.note = "先去 DeepSeek 设置填好密钥。原录音还在。"
		return
	}
	s.note = ""
	var notes []domain.PlaneNote
	a.runPlaneReviewTask(90*time.Second, func(ctx context.Context) error {
		consent, err := mygo.Dialog.Message(mygo.MessageOptions{
			Type: mygo.MessageQuestion, Title: "转成文字",
			Message: "会把这一条录音发送到你配置的语音服务。原录音会保留。",
			Buttons: []string{"取消", "转写"}, CancelButton: 0,
		})
		if err != nil || consent.Button != 1 {
			return err
		}
		if err := a.Deps.Plane.TranscribeNote(ctx, id); err != nil {
			return err
		}
		notes = a.Deps.Plane.Notes()
		return nil
	}, func(err error) {
		switch {
		case errors.Is(err, service.ErrLongPlaneAudio), errors.Is(err, service.ErrEmptyPlaneASR):
			s.note = err.Error()
		case ai.IsConfigUnusableError(err):
			s.note = "检查一下 DeepSeek 设置。原录音还在。"
		case err != nil:
			s.note = "这次没转成文字，原录音还在。"
		case notes != nil:
			s.notes, s.note = notes, "文字已记下，原录音也在。"
		}
	})
}
