package domain

import "time"

// PlaneNote belongs to the local Excalidraw draft. Neither the user's words
// nor the original recording are replaced by a transcription.
type PlaneNote struct {
	ID         string    `json:"id"`
	Text       string    `json:"text,omitempty"`
	AudioPath  string    `json:"audio_path,omitempty"`
	DurationMS int       `json:"duration_ms,omitempty"`
	Transcript string    `json:"transcript,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
