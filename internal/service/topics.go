package service

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
)

// LongCaptureRunes is how long a capture's words must be before it is worth
// splitting by topic. Shorter notes stay whole as one moment.
const LongCaptureRunes = 200

// Topic is the one way ideas are grouped. An idea's folder and a timeline
// axis are the same topic when their names match (domain.SameAxisName).
type Topic struct {
	Name     string
	Count    int
	LatestAt time.Time
	Theme    domain.OrbTheme
}

// TopicMoment is one point on a topic's timeline: either a whole capture or,
// when a long capture was split by topic, the slice that belongs here.
type TopicMoment struct {
	ID           string
	Topic        string
	Title        string
	Body         string
	Place        string
	Modality     string
	AudioPath    string
	ImagePath    string
	NodeID       string
	EvidenceID   string
	CardID       string
	ChunkStartMs int
	DurationMs   int
	CapturedAt   time.Time
}

// ListTopics returns every topic that holds at least one moment, most
// recently touched first.
func (s *OrganizeService) ListTopics() ([]Topic, error) {
	moments, err := s.TopicMoments("")
	if err != nil {
		return nil, err
	}
	nodes, err := s.store.ListNodes()
	if err != nil {
		return nil, err
	}
	themeVotes := map[string]map[domain.OrbTheme]int{}
	for _, n := range nodes {
		key := topicKey(domain.ResolveIdeaFolder(n))
		if themeVotes[key] == nil {
			themeVotes[key] = map[domain.OrbTheme]int{}
		}
		themeVotes[key][domain.NormalizeTheme(string(n.Theme))]++
	}

	byKey := map[string]*Topic{}
	var order []string
	for _, m := range moments {
		key := topicKey(m.Topic)
		t, ok := byKey[key]
		if !ok {
			t = &Topic{Name: m.Topic}
			byKey[key] = t
			order = append(order, key)
		}
		t.Count++
		if m.CapturedAt.After(t.LatestAt) {
			t.LatestAt = m.CapturedAt
		}
	}
	// Ideas without any capture yet (imported or hand-made) still own a topic.
	seenNode := map[string]bool{}
	for _, m := range moments {
		seenNode[m.NodeID] = true
	}
	for _, n := range nodes {
		if seenNode[n.ID] {
			continue
		}
		name := domain.ResolveIdeaFolder(n)
		key := topicKey(name)
		t, ok := byKey[key]
		if !ok {
			t = &Topic{Name: name}
			byKey[key] = t
			order = append(order, key)
		}
		t.Count++
		if n.UpdatedAt.After(t.LatestAt) {
			t.LatestAt = n.UpdatedAt
		}
	}

	out := make([]Topic, 0, len(order))
	for _, key := range order {
		t := *byKey[key]
		t.Theme = domain.ThemeCoral
		best := 0
		for theme, n := range themeVotes[key] {
			if n > best || (n == best && theme < t.Theme) {
				best, t.Theme = n, theme
			}
		}
		out = append(out, t)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].LatestAt.Equal(out[j].LatestAt) {
			return out[i].LatestAt.After(out[j].LatestAt)
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// TopicNames lists topic names for prompts that should reuse existing topics.
func (s *OrganizeService) TopicNames() []string {
	topics, err := s.ListTopics()
	if err != nil {
		return nil
	}
	names := make([]string, len(topics))
	for i, t := range topics {
		names[i] = t.Name
	}
	return names
}

// TopicMoments returns the timeline of one topic, newest first. An empty name
// returns every topic mixed together. A capture that was split by topic shows
// up as its slices, never also as a whole, so nothing appears twice.
func (s *OrganizeService) TopicMoments(name string) ([]TopicMoment, error) {
	nodes, err := s.store.ListNodes()
	if err != nil {
		return nil, err
	}
	evidences, err := s.store.ListAllEvidences()
	if err != nil {
		return nil, err
	}
	axes, err := s.store.ListAxes()
	if err != nil {
		return nil, err
	}
	cards, err := s.store.ListCards()
	if err != nil {
		return nil, err
	}

	want := strings.TrimSpace(name)
	match := func(topic string) bool {
		return want == "" || domain.SameAxisName(topic, want)
	}

	nodeByID := make(map[string]domain.IdeaNode, len(nodes))
	for _, n := range nodes {
		nodeByID[n.ID] = n
	}
	evByID := make(map[string]domain.RawEvidence, len(evidences))
	for _, ev := range evidences {
		evByID[ev.ID] = ev
	}
	axisName := make(map[string]string, len(axes))
	for _, axis := range axes {
		axisName[axis.ID] = axis.Name
	}

	split := map[string]bool{}
	var out []TopicMoment
	for _, card := range cards {
		ev, ok := evByID[card.EvidenceID]
		if !ok {
			continue
		}
		split[card.EvidenceID] = true
		topic := strings.TrimSpace(axisName[card.AxisID])
		if topic == "" {
			topic = strings.TrimSpace(card.EventName)
		}
		if !match(topic) {
			continue
		}
		at := card.CapturedAt
		if at.IsZero() {
			at = ev.CapturedAt
		}
		out = append(out, TopicMoment{
			ID:           "card:" + card.ID,
			Topic:        topic,
			Title:        card.Title,
			Body:         card.Body,
			Place:        card.Place,
			Modality:     ev.Modality,
			AudioPath:    ev.AudioPath,
			ImagePath:    firstNonEmpty(card.ImagePath, ev.ImagePath),
			NodeID:       ev.NodeID,
			EvidenceID:   ev.ID,
			CardID:       card.ID,
			ChunkStartMs: card.ChunkStartMs,
			DurationMs:   ev.DurationMs,
			CapturedAt:   at,
		})
	}

	for _, ev := range evidences {
		if split[ev.ID] {
			continue
		}
		node, ok := nodeByID[ev.NodeID]
		if !ok {
			continue
		}
		topic := domain.ResolveIdeaFolder(node)
		if !match(topic) {
			continue
		}
		out = append(out, TopicMoment{
			ID:         "ev:" + ev.ID,
			Topic:      topic,
			Title:      node.Title,
			Body:       strings.TrimSpace(ev.RawText),
			Place:      strings.TrimSpace(ev.Scene.Location),
			Modality:   ev.Modality,
			AudioPath:  ev.AudioPath,
			ImagePath:  ev.ImagePath,
			NodeID:     node.ID,
			EvidenceID: ev.ID,
			DurationMs: ev.DurationMs,
			CapturedAt: ev.CapturedAt,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].CapturedAt.Equal(out[j].CapturedAt) {
			return out[i].CapturedAt.After(out[j].CapturedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// MoveToTopic puts an idea under another topic, creating the topic when it is
// new. Slices of its captures that sat in its old topic move along; slices a
// long capture had sent to other topics stay where they are.
func (s *OrganizeService) MoveToTopic(nodeID, name string) (domain.IdeaNode, error) {
	name = strings.TrimSpace(strings.Trim(name, "/\\#＃"))
	if name == "" {
		return domain.IdeaNode{}, fmt.Errorf("主题名不能是空的")
	}
	node, err := s.store.GetNode(nodeID)
	if err != nil {
		return domain.IdeaNode{}, err
	}
	oldTopic := domain.ResolveIdeaFolder(node)
	if existing := s.canonicalTopicName(name); existing != "" {
		name = existing
	}
	node.Folder = name
	node.UpdatedAt = time.Now()
	if err := s.store.UpsertNode(node); err != nil {
		return domain.IdeaNode{}, err
	}

	evs, err := s.store.ListEvidencesByNode(node.ID)
	if err != nil {
		return node, err
	}
	mine := map[string]bool{}
	for _, ev := range evs {
		mine[ev.ID] = true
	}
	cards, err := s.store.ListCards()
	if err != nil {
		return node, err
	}
	axes, err := s.store.ListAxes()
	if err != nil {
		return node, err
	}
	axisName := map[string]string{}
	for _, axis := range axes {
		axisName[axis.ID] = axis.Name
	}
	var target domain.TimelineAxis
	for _, card := range cards {
		if !mine[card.EvidenceID] || !domain.SameAxisName(axisName[card.AxisID], oldTopic) {
			continue
		}
		if target.ID == "" {
			target, err = s.axisNamed(name, axes)
			if err != nil {
				return node, err
			}
		}
		card.AxisID = target.ID
		card.EventName = target.Name
		if err := s.store.UpsertCard(card); err != nil {
			return node, err
		}
	}
	return node, nil
}

func (s *OrganizeService) canonicalTopicName(name string) string {
	for _, existing := range s.TopicNames() {
		if domain.SameAxisName(existing, name) {
			return existing
		}
	}
	return ""
}

func (s *OrganizeService) axisNamed(name string, axes []domain.TimelineAxis) (domain.TimelineAxis, error) {
	now := time.Now()
	for _, axis := range axes {
		if domain.SameAxisName(axis.Name, name) {
			axis.UpdatedAt = now
			return axis, s.store.UpsertAxis(axis)
		}
	}
	axis := domain.TimelineAxis{
		ID:        fmt.Sprintf("axis_%d_%d", now.UnixNano(), len(axes)),
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return axis, s.store.UpsertAxis(axis)
}

func topicKey(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), ""))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
