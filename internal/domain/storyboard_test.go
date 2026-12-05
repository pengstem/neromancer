package domain

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestStoryboardValidationAndCopy(t *testing.T) {
	data, err := os.ReadFile("../testdata/storyboard.json")
	if err != nil {
		t.Fatal(err)
	}
	var valid Storyboard
	if err := json.Unmarshal(data, &valid); err != nil {
		t.Fatal(err)
	}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		edit func(*Storyboard)
	}{
		{"empty title", func(s *Storyboard) { s.Title = " " }},
		{"no frames", func(s *Storyboard) { s.Frames = nil }},
		{"missing caption", func(s *Storyboard) { s.Frames[0].Caption = "" }},
		{"unbounded duration", func(s *Storyboard) { s.Frames[0].HoldMS = 100000 }},
		{"off canvas", func(s *Storyboard) { s.Frames[0].Items[1].X = 3 }},
		{"oversized control character", func(s *Storyboard) { s.Frames[0].Items[1].Text = "3\n4" }},
		{"duplicate identity", func(s *Storyboard) { s.Frames[0].Items[1].ID = "heading" }},
		{"changed identity", func(s *Storyboard) { s.Frames[1].Items[1].Kind = StoryBox }},
		{"disallowed color", func(s *Storyboard) { s.Frames[0].Items[1].Color = "#ff0000" }},
		{"disallowed kind", func(s *Storyboard) { s.Frames[0].Items[1].Kind = "python" }},
		{"arrow missing endpoint", func(s *Storyboard) { s.Frames[1].Items[3].ToX = 0 }},
		{"bad grid index", func(s *Storyboard) { s.Frames[0].Items[3].Lit[0] = 6 }},
		{"duplicate grid index", func(s *Storyboard) { s.Frames[1].Items[5].Lit[1] = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			board := valid.Clone()
			tc.edit(&board)
			if err := board.Validate(); err == nil {
				t.Fatal("invalid storyboard accepted")
			}
		})
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("editing a copy changed the saved storyboard: %v", err)
	}
	version := VisualVersion{Kind: VisualLesson, Storyboard: &valid}
	if version.StepCount() != 3 || version.StepHold(1) != 1300*time.Millisecond {
		t.Fatalf("storyboard playback = %d steps, hold %v", version.StepCount(), version.StepHold(1))
	}
	legacy := VisualVersion{Kind: VisualLesson, Frames: []LessonFrame{{Caption: "之前的分步"}}}
	if legacy.StepCount() != 1 || legacy.StepHold(0) != 900*time.Millisecond {
		t.Fatal("legacy playback changed")
	}
}
