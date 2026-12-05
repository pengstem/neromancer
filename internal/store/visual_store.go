package store

import (
	"fmt"
	"sort"
	"strings"

	"github.com/pengstem/neromancer/internal/domain"
)

// ListVisuals returns workbench pieces, most recently touched first.
func (s *Store) ListVisuals() ([]domain.VisualArtifact, error) {
	if s == nil {
		return nil, fmt.Errorf("工作台还没准备好")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.VisualArtifact, 0, len(s.data.Visuals))
	for _, art := range s.data.Visuals {
		out = append(out, art.Clone())
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

func (s *Store) GetVisual(id string) (domain.VisualArtifact, error) {
	if s == nil {
		return domain.VisualArtifact{}, fmt.Errorf("工作台还没准备好")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	art, ok := s.data.Visuals[id]
	if !ok {
		return domain.VisualArtifact{}, ErrNotFound
	}
	return art.Clone(), nil
}

// UpsertVisual stores one piece and every look it has had.
// It stays beside the inspiration notes and does not change them.
func (s *Store) UpsertVisual(art domain.VisualArtifact) error {
	if s == nil {
		return fmt.Errorf("工作台还没准备好")
	}
	if strings.TrimSpace(art.ID) == "" {
		return fmt.Errorf("这张图还没有编号")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMapsLocked()
	previous, existed := s.data.Visuals[art.ID]
	s.data.Visuals[art.ID] = art.Clone()
	if err := s.flushLocked(); err != nil {
		if existed {
			s.data.Visuals[art.ID] = previous
		} else {
			delete(s.data.Visuals, art.ID)
		}
		return err
	}
	return nil
}
