package store

import (
	"slices"

	"github.com/pengstem/neromancer/internal/domain"
)

// PlaneNotes returns comments on the local plane draft in capture order.
func (s *Store) PlaneNotes() []domain.PlaneNote {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.data.PlaneNotes)
}

func (s *Store) AddPlaneNote(note domain.PlaneNote) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.PlaneNotes = append(s.data.PlaneNotes, note)
	if err := s.flushLocked(); err != nil {
		s.data.PlaneNotes = s.data.PlaneNotes[:len(s.data.PlaneNotes)-1]
		return err
	}
	return nil
}

// SetPlaneTranscript only updates the optional text derived from the recording.
func (s *Store) SetPlaneTranscript(id, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.PlaneNotes {
		note := &s.data.PlaneNotes[i]
		if note.ID != id {
			continue
		}
		before := note.Transcript
		note.Transcript = text
		if err := s.flushLocked(); err != nil {
			note.Transcript = before
			return err
		}
		return nil
	}
	return ErrNotFound
}
