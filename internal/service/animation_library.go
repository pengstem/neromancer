package service

import (
	"slices"

	"github.com/pengstem/neromancer/internal/domain"
)

// AnimationLibrary returns playable works in the same order as the vault.
// Old bundled permutations are omitted, but a new storyboard with the same
// title remains a user's work. Still sketches are not put on the video shelf.
func AnimationLibrary(works []domain.VisualArtifact) []domain.VisualArtifact {
	out := slices.Clone(works)
	return slices.DeleteFunc(out, func(art domain.VisualArtifact) bool {
		look, ok := art.CurrentVersion()
		if !ok || look.StepCount() == 0 {
			return true
		}
		if art.Title != "全排列" {
			return false
		}
		for _, version := range art.Versions {
			if version.Storyboard != nil || version.Script != domain.LessonPermute {
				return false
			}
		}
		return true
	})
}
