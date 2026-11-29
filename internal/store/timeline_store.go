package store

import (
	"fmt"
	"strings"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
)

// ListAxes returns timeline threads, most recently updated first.
func (s *Store) ListAxes() ([]domain.TimelineAxis, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	axes := make([]domain.TimelineAxis, 0, len(s.data.TimelineAxes))
	for _, axis := range s.data.TimelineAxes {
		axes = append(axes, axis)
	}
	return domain.OrderAxesRecentFirst(axes), nil
}

// UpsertAxis inserts or updates one thread.
func (s *Store) UpsertAxis(axis domain.TimelineAxis) error {
	if strings.TrimSpace(axis.ID) == "" {
		return fmt.Errorf("时间线还没有名字")
	}
	if strings.TrimSpace(axis.Name) == "" {
		return fmt.Errorf("时间线还没有名字")
	}
	if axis.CreatedAt.IsZero() {
		axis.CreatedAt = time.Now()
	}
	if axis.UpdatedAt.IsZero() {
		axis.UpdatedAt = time.Now()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMapsLocked()
	s.data.TimelineAxes[axis.ID] = axis
	return s.flushLocked()
}

// ListCards returns every timeline card.
func (s *Store) ListCards() ([]domain.TimelineCard, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.TimelineCard, len(s.data.TimelineCards))
	copy(out, s.data.TimelineCards)
	return out, nil
}

// UpsertCard inserts or replaces one card.
func (s *Store) UpsertCard(card domain.TimelineCard) error {
	if strings.TrimSpace(card.ID) == "" || strings.TrimSpace(card.AxisID) == "" {
		return fmt.Errorf("这张卡片还不完整")
	}
	if strings.TrimSpace(card.Title) == "" {
		return fmt.Errorf("这张卡片还没有那句人话")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.TimelineCards {
		if s.data.TimelineCards[i].ID == card.ID {
			s.data.TimelineCards[i] = card
			return s.flushLocked()
		}
	}
	s.data.TimelineCards = append(s.data.TimelineCards, card)
	return s.flushLocked()
}

// NextCardSeq returns the next append-order number.
func (s *Store) NextCardSeq() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	maxSeq := 0
	for _, card := range s.data.TimelineCards {
		if card.Seq > maxSeq {
			maxSeq = card.Seq
		}
	}
	return maxSeq + 1
}

// GetEvidence returns one immutable capture.
func (s *Store) GetEvidence(id string) (domain.RawEvidence, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, ev := range s.data.Evidences {
		if ev.ID == id {
			return ev, nil
		}
	}
	return domain.RawEvidence{}, ErrNotFound
}

// FillEvidenceTranscript writes a transcript into an evidence that does not have one yet.
// Existing original words stay as they are. The audio path is never changed.
func (s *Store) FillEvidenceTranscript(id, text string, durationMs int) error {
	text = strings.TrimSpace(text)
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Evidences {
		if s.data.Evidences[i].ID != id {
			continue
		}
		if strings.TrimSpace(s.data.Evidences[i].RawText) == "" && text != "" {
			s.data.Evidences[i].RawText = text
		}
		if s.data.Evidences[i].DurationMs == 0 && durationMs > 0 {
			s.data.Evidences[i].DurationMs = durationMs
		}
		return s.flushLocked()
	}
	return ErrNotFound
}
