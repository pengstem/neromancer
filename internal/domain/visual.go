package domain

import (
	"slices"
	"time"
)

// VisualKind says whether a piece is a still sketch or a step-by-step lesson.
type VisualKind string

const (
	VisualSketch VisualKind = "sketch"
	VisualLesson VisualKind = "lesson"
)

// VisualStatus is where a piece is in the making.
type VisualStatus string

const (
	VisualReady      VisualStatus = "ready"
	VisualGenerating VisualStatus = "generating"
	VisualFailed     VisualStatus = "failed"
	VisualCanceled   VisualStatus = "canceled"
)

// LessonScript names which prepared lesson a version plays.
type LessonScript string

const (
	LessonPermute LessonScript = "permute"
	LessonDilate  LessonScript = "dilate"
)

// SketchScene is the still picture: a vase and its tulips.
// Vase is a spoken color name, "钴蓝" or "琥珀".
type SketchScene struct {
	Vase   string `json:"vase"`
	Tulips int    `json:"tulips"`
	Note   string `json:"note"`
}

// LessonFrame is one step of a lesson.
// Grid 0 means a row of words. A positive Grid is a square of cells, and On marks the lit ones.
type LessonFrame struct {
	Caption string   `json:"caption"`
	Path    []string `json:"path,omitempty"`
	Left    []string `json:"left,omitempty"`
	Done    bool     `json:"done,omitempty"`
	Grid    int      `json:"grid,omitempty"`
	On      []int    `json:"on,omitempty"`
	Amber   bool     `json:"amber,omitempty"`
}

// VisualVersion is one saved look of a piece.
// Parent is the look this one was changed from. Zero means it is the first.
type VisualVersion struct {
	Number      int           `json:"number"`
	Parent      int           `json:"parent,omitempty"`
	Instruction string        `json:"instruction"`
	Kind        VisualKind    `json:"kind"`
	Script      LessonScript  `json:"script,omitempty"`
	Sketch      SketchScene   `json:"sketch,omitempty"`
	Frames      []LessonFrame `json:"frames,omitempty"`
	Storyboard  *Storyboard   `json:"storyboard,omitempty"`
}

// StepCount and StepHold let the same playback controls drive saved samples
// and generated storyboards.
func (v VisualVersion) StepCount() int {
	if v.Kind != VisualLesson {
		return 0
	}
	if v.Storyboard != nil {
		return len(v.Storyboard.Frames)
	}
	return len(v.Frames)
}

func (v VisualVersion) StepHold(index int) time.Duration {
	if v.Storyboard != nil && index >= 0 && index < len(v.Storyboard.Frames) {
		return time.Duration(v.Storyboard.Frames[index].HoldMS) * time.Millisecond
	}
	return 900 * time.Millisecond
}

// VisualArtifact is one piece and every look it has had.
type VisualArtifact struct {
	ID        string          `json:"id"`
	Title     string          `json:"title"`
	Kind      VisualKind      `json:"kind"`
	Status    VisualStatus    `json:"status"`
	Current   int             `json:"current"`
	TaskID    string          `json:"task_id,omitempty"`
	Error     string          `json:"error,omitempty"`
	UpdatedAt time.Time       `json:"updated_at,omitempty"`
	Versions  []VisualVersion `json:"versions,omitempty"`
}

// NewestNumber is the highest look number. The piece may be showing an older one.
func (a VisualArtifact) NewestNumber() int {
	n := 0
	for _, v := range a.Versions {
		if v.Number > n {
			n = v.Number
		}
	}
	return n
}

// Version returns one saved look by its number.
func (a VisualArtifact) Version(n int) (VisualVersion, bool) {
	for _, v := range a.Versions {
		if v.Number == n {
			return v, true
		}
	}
	return VisualVersion{}, false
}

// CurrentVersion returns the look the piece is showing now.
func (a VisualArtifact) CurrentVersion() (VisualVersion, bool) {
	return a.Version(a.Current)
}

// Clone isolates a work's saved versions from the caller's slices and pointers.
func (a VisualArtifact) Clone() VisualArtifact {
	a.Versions = slices.Clone(a.Versions)
	for i := range a.Versions {
		v := &a.Versions[i]
		v.Frames = slices.Clone(v.Frames)
		for j := range v.Frames {
			f := &v.Frames[j]
			f.Path = slices.Clone(f.Path)
			f.Left = slices.Clone(f.Left)
			f.On = slices.Clone(f.On)
		}
		if v.Storyboard != nil {
			board := v.Storyboard.Clone()
			v.Storyboard = &board
		}
	}
	return a
}
