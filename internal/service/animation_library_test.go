package service

import (
	"testing"

	"github.com/pengstem/neromancer/internal/domain"
)

func TestAnimationLibraryRetiresSamplesWithoutHidingNewWork(t *testing.T) {
	oldSketch := domain.VisualArtifact{ID: "vase", Title: "郁金香花瓶", Current: 1,
		Versions: []domain.VisualVersion{{Number: 1, Kind: domain.VisualSketch}}}
	oldLesson := domain.VisualArtifact{ID: "old", Title: "全排列", Current: 1,
		Versions: []domain.VisualVersion{{Number: 1, Kind: domain.VisualLesson, Script: domain.LessonPermute,
			Frames: []domain.LessonFrame{{Caption: "样稿"}}}}}
	board := storyboardFixture(t)
	newLesson := domain.VisualArtifact{ID: "new", Title: "全排列", Current: 1,
		Versions: []domain.VisualVersion{{Number: 1, Kind: domain.VisualLesson, Storyboard: &board}}}
	works := []domain.VisualArtifact{oldSketch, oldLesson, newLesson}
	got := AnimationLibrary(works)
	if len(got) != 1 || got[0].ID != "new" || works[0].ID != "vase" || works[1].ID != "old" {
		t.Fatalf("retiring examples should change only the shelf: %+v", got)
	}
}
