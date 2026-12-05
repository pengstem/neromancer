package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	StoryboardWidth      = 100
	StoryboardHeight     = 60
	StoryboardTransition = 400 * time.Millisecond

	maxStoryboardFrames     = 8
	maxStoryboardItems      = 10
	maxStoryboardPlacements = 48
)

// Storyboard is a short animation made of complete, declarative keyframes.
// A stable item ID lets both renderers move the same object between steps.
type Storyboard struct {
	Title  string            `json:"title"`
	Frames []StoryboardFrame `json:"frames"`
}

type StoryboardFrame struct {
	Caption string      `json:"caption"`
	HoldMS  int         `json:"hold_ms"`
	Items   []StoryItem `json:"items"`
}

type StoryItemKind string

const (
	StoryText   StoryItemKind = "text"
	StoryCircle StoryItemKind = "circle"
	StoryBox    StoryItemKind = "box"
	StoryArrow  StoryItemKind = "arrow"
	StoryGrid   StoryItemKind = "grid"
)

type StoryColor string

// Hex is the shared scene palette (not the application's UI theme).
// Unknown colors yield an empty string so they can be rejected at the boundary.
func (c StoryColor) Hex() string {
	switch c {
	case "ink":
		return "#302a24"
	case "blue":
		return "#315a90"
	case "teal":
		return "#266a62"
	case "gold":
		return "#94601c"
	case "rose":
		return "#a04350"
	case "slate":
		return "#565d67"
	default:
		return ""
	}
}

// StoryItem uses a 100×60 canvas with its origin at the top left. X and Y
// are the center of an item except for arrows, where they are the tail.
// Lit lists zero-based cell indices in row-major order, for grids only.
type StoryItem struct {
	ID    string        `json:"id"`
	Kind  StoryItemKind `json:"kind"`
	Color StoryColor    `json:"color"`
	X     int           `json:"x"`
	Y     int           `json:"y"`
	W     int           `json:"w,omitempty"`
	H     int           `json:"h,omitempty"`
	Text  string        `json:"text,omitempty"`
	ToX   int           `json:"to_x,omitempty"`
	ToY   int           `json:"to_y,omitempty"`
	Rows  int           `json:"rows,omitempty"`
	Cols  int           `json:"cols,omitempty"`
	Lit   []int         `json:"lit,omitempty"`
}

// Validate bounds both geometry and work for the native preview and Manim.
// No item can reference files, URLs, fonts, expressions, or executable code.
func (s Storyboard) Validate() error {
	if !validStoryText(s.Title, 28, true) {
		return fmt.Errorf("title needs 1–28 visible characters")
	}
	if len(s.Frames) < 2 || len(s.Frames) > maxStoryboardFrames {
		return fmt.Errorf("need 2–%d frames", maxStoryboardFrames)
	}
	seen := make(map[string]StoryItem)
	placements := 0
	for i, frame := range s.Frames {
		if !validStoryText(frame.Caption, 60, true) || frame.HoldMS < 800 || frame.HoldMS > 3000 || len(frame.Items) == 0 || len(frame.Items) > maxStoryboardItems {
			return fmt.Errorf("frame %d needs a short caption, hold_ms 800–3000, and 1–%d items", i+1, maxStoryboardItems)
		}
		placements += len(frame.Items)
		if placements > maxStoryboardPlacements {
			return fmt.Errorf("at most %d item placements across all frames", maxStoryboardPlacements)
		}
		ids := make(map[string]bool, len(frame.Items))
		for j, item := range frame.Items {
			if err := item.validate(); err != nil {
				return fmt.Errorf("frame %d item %d: %w", i+1, j+1, err)
			}
			if ids[item.ID] {
				return fmt.Errorf("frame %d repeats an item id", i+1)
			}
			ids[item.ID] = true
			if prev, ok := seen[item.ID]; ok && (prev.Kind != item.Kind || prev.Rows != item.Rows || prev.Cols != item.Cols) {
				return fmt.Errorf("frame %d changes an existing item's kind or grid dimensions", i+1)
			}
			seen[item.ID] = item
		}
	}
	return nil
}

func (e StoryItem) validate() error {
	if !validStoryID(e.ID) || e.Color.Hex() == "" || !storyPointOnCanvas(e.X, e.Y) {
		return fmt.Errorf("need a simple id, a palette color, and an on-canvas position")
	}
	if e.Kind == StoryArrow {
		if !storyPointOnCanvas(e.ToX, e.ToY) || e.W != 0 || e.H != 0 || e.Text != "" || e.Rows != 0 || e.Cols != 0 || len(e.Lit) > 0 {
			return fmt.Errorf("arrows use only two on-canvas points")
		}
		dx, dy := e.ToX-e.X, e.ToY-e.Y
		if dx*dx+dy*dy < 16 {
			return fmt.Errorf("arrow must be at least 4 units long")
		}
		return nil
	}
	if e.ToX != 0 || e.ToY != 0 || e.W < 6 || e.W > StoryboardWidth || e.H < 6 || e.H > StoryboardHeight ||
		e.X*2-e.W < 4 || e.X*2+e.W > (StoryboardWidth-2)*2 || e.Y*2-e.H < 4 || e.Y*2+e.H > (StoryboardHeight-2)*2 {
		return fmt.Errorf("item bounds must fit inside the canvas with a 2-unit margin")
	}
	if e.Kind == StoryGrid {
		if e.Text != "" || e.Rows < 2 || e.Rows > 8 || e.Cols < 2 || e.Cols > 8 || e.W < e.Cols*4 || e.H < e.Rows*4 {
			return fmt.Errorf("grid needs 2–8 rows and columns, with cells at least 4 units wide and tall")
		}
		if len(e.Lit) > e.Rows*e.Cols {
			return fmt.Errorf("too many lit grid cells")
		}
		var seen [64]bool
		for _, n := range e.Lit {
			if n < 0 || n >= e.Rows*e.Cols || seen[n] {
				return fmt.Errorf("lit grid cells must be unique indices in the grid")
			}
			seen[n] = true
		}
		return nil
	}
	if e.Rows != 0 || e.Cols != 0 || len(e.Lit) > 0 {
		return fmt.Errorf("only grids have rows, cols, or lit cells")
	}
	switch e.Kind {
	case StoryText:
		if !validStoryText(e.Text, 24, true) {
			return fmt.Errorf("text items need 1–24 visible characters")
		}
	case StoryCircle, StoryBox:
		if e.Kind == StoryCircle && e.W != e.H {
			return fmt.Errorf("circle width and height must be equal")
		}
		if !validStoryText(e.Text, 12, false) {
			return fmt.Errorf("shape labels can have at most 12 visible characters")
		}
	default:
		return fmt.Errorf("unknown item kind")
	}
	return nil
}

func storyPointOnCanvas(x, y int) bool {
	return x >= 2 && x <= StoryboardWidth-2 && y >= 2 && y <= StoryboardHeight-2
}

func validStoryID(s string) bool {
	if len(s) == 0 || len(s) > 20 || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for _, r := range s {
		if r != '_' && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func validStoryText(s string, limit int, required bool) bool {
	return (!required || strings.TrimSpace(s) != "") && utf8.ValidString(s) &&
		utf8.RuneCountInString(s) <= limit && strings.IndexFunc(s, unicode.IsControl) == -1
}

func (s Storyboard) Clone() Storyboard {
	s.Frames = slices.Clone(s.Frames)
	for i := range s.Frames {
		frame := &s.Frames[i]
		frame.Items = slices.Clone(frame.Items)
		for j := range frame.Items {
			frame.Items[j].Lit = slices.Clone(frame.Items[j].Lit)
		}
	}
	return s
}
