package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

// TimelineService files split recordings onto threads. The audio file stays whole.
type TimelineService struct {
	store *store.Store
	ai    *ai.Client
}

// NewTimelineService constructs a TimelineService.
func NewTimelineService(st *store.Store, aiClient *ai.Client) *TimelineService {
	return &TimelineService{store: st, ai: aiClient}
}

// Place splits one saved capture onto timeline cards, one card per topic it
// talks about. known lists existing topic names so the model reuses them.
// The caller decides whether this capture is long enough to be worth splitting.
func (s *TimelineService) Place(ctx context.Context, ev domain.RawEvidence, known ...string) ([]domain.TimelineCard, error) {
	if s == nil || s.store == nil {
		return nil, fmt.Errorf("时间线还没准备好")
	}
	if s.ai == nil || !s.ai.Configured() {
		return nil, ai.ErrMissingAPIKey
	}
	chunks, transcript, err := s.transcriptOf(ctx, ev)
	if err != nil {
		return nil, err
	}
	segments, err := s.ai.SplitTimeline(ctx, transcript, chunks, known...)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	seq := s.store.NextCardSeq()
	var made []domain.TimelineCard
	for i, seg := range segments {
		axis, err := s.axisFor(seg.EventName, now)
		if err != nil {
			return nil, err
		}
		image := ""
		if i == 0 {
			image = strings.TrimSpace(ev.ImagePath)
		}
		card := domain.TimelineCard{
			ID:           fmt.Sprintf("card_%d_%d", now.UnixNano(), i),
			AxisID:       axis.ID,
			EvidenceID:   ev.ID,
			Title:        seg.Title,
			EventName:    seg.EventName,
			Place:        strings.TrimSpace(ev.Scene.Location),
			Body:         seg.Text,
			ImagePath:    image,
			ChunkStartMs: seg.ChunkStartMs,
			CapturedAt:   ev.CapturedAt,
			Seq:          seq + i,
		}
		if card.CapturedAt.IsZero() {
			card.CapturedAt = now
		}
		if err := s.store.UpsertCard(card); err != nil {
			return nil, err
		}
		made = append(made, card)
	}
	return made, nil
}

func (s *TimelineService) transcriptOf(ctx context.Context, ev domain.RawEvidence) ([]domain.TranscriptChunk, string, error) {
	if text := strings.TrimSpace(ev.RawText); text != "" {
		chunks := []domain.TranscriptChunk{{StartMs: 0, Text: text}}
		joined, _ := domain.JoinTranscript(chunks)
		return chunks, joined, nil
	}
	if strings.TrimSpace(ev.AudioPath) == "" {
		return nil, "", fmt.Errorf("这段还没有文字，切不开")
	}
	chunks, durationMs, err := s.ai.TranscribeChunks(ctx, ev.AudioPath)
	if err != nil {
		return nil, "", err
	}
	joined, _ := domain.JoinTranscript(chunks)
	if err := s.store.FillEvidenceTranscript(ev.ID, joined, durationMs); err != nil {
		return nil, "", err
	}
	return chunks, joined, nil
}

func (s *TimelineService) axisFor(eventName string, now time.Time) (domain.TimelineAxis, error) {
	axes, err := s.store.ListAxes()
	if err != nil {
		return domain.TimelineAxis{}, err
	}
	for _, axis := range axes {
		if domain.SameAxisName(axis.Name, eventName) {
			axis.UpdatedAt = now
			if err := s.store.UpsertAxis(axis); err != nil {
				return domain.TimelineAxis{}, err
			}
			return axis, nil
		}
	}
	axis := domain.TimelineAxis{
		ID:        fmt.Sprintf("axis_%d_%d", now.UnixNano(), len(axes)),
		Name:      strings.TrimSpace(eventName),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.UpsertAxis(axis); err != nil {
		return domain.TimelineAxis{}, err
	}
	return axis, nil
}

// RenameCard keeps a title the user typed. An empty edit is ignored.
func (s *TimelineService) RenameCard(id, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return fmt.Errorf("这句标题还空着")
	}
	cards, err := s.store.ListCards()
	if err != nil {
		return err
	}
	for _, card := range cards {
		if card.ID != id {
			continue
		}
		if card.Title == title {
			return nil
		}
		card.Title = title
		card.TitleEdited = true
		return s.store.UpsertCard(card)
	}
	return store.ErrNotFound
}

// Answer reads every axis's original words for this one question.
func (s *TimelineService) Answer(ctx context.Context, question string) (string, error) {
	if s.ai == nil || !s.ai.Configured() {
		return "", ai.ErrMissingAPIKey
	}
	axes, cards, err := s.snapshot()
	if err != nil {
		return "", err
	}
	return s.ai.AnswerTimeline(ctx, question, axes, cards)
}

// WritePortrait writes a portrait only after the user allows it this time.
func (s *TimelineService) WritePortrait(ctx context.Context, allowed bool) (string, error) {
	if !allowed {
		return "", fmt.Errorf("还没有允许写画像")
	}
	if s.ai == nil || !s.ai.Configured() {
		return "", ai.ErrMissingAPIKey
	}
	axes, cards, err := s.snapshot()
	if err != nil {
		return "", err
	}
	spans := domain.StratifiedPortraitSample(axes, cards)
	portrait, err := s.ai.WritePortrait(ctx, spans)
	if err != nil {
		return "", err
	}
	if err := s.store.SetSetting("timeline_portrait", portrait); err != nil {
		return "", err
	}
	return portrait, nil
}

// LatestPortrait returns the last portrait the user allowed. It does not write a new one.
func (s *TimelineService) LatestPortrait() string {
	if s == nil || s.store == nil {
		return ""
	}
	v, _ := s.store.GetSetting("timeline_portrait")
	return strings.TrimSpace(v)
}

// snapshot returns every topic as an axis and every moment on it as a card,
// so chat and portrait read the user's whole notebook: whole captures as well
// as the slices of long ones, each exactly once.
func (s *TimelineService) snapshot() ([]domain.TimelineAxis, []domain.TimelineCard, error) {
	moments, err := NewOrganizeService(s.store).TopicMoments("")
	if err != nil {
		return nil, nil, err
	}
	axisByKey := map[string]domain.TimelineAxis{}
	var axes []domain.TimelineAxis
	cards := make([]domain.TimelineCard, 0, len(moments))
	for i, m := range moments {
		if strings.TrimSpace(m.Body) == "" {
			continue
		}
		key := topicKey(m.Topic)
		axis, ok := axisByKey[key]
		if !ok {
			axis = domain.TimelineAxis{ID: "topic_" + key, Name: m.Topic, CreatedAt: m.CapturedAt, UpdatedAt: m.CapturedAt}
			axisByKey[key] = axis
			axes = append(axes, axis)
		}
		cards = append(cards, domain.TimelineCard{
			ID:         m.ID,
			AxisID:     axis.ID,
			EvidenceID: m.EvidenceID,
			Title:      m.Title,
			EventName:  m.Topic,
			Place:      m.Place,
			Body:       m.Body,
			CapturedAt: m.CapturedAt,
			Seq:        len(moments) - i,
		})
	}
	return axes, cards, nil
}
