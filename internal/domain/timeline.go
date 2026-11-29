package domain

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// TranscriptChunk is one time-ordered piece of a recording's transcript.
// StartMs is where this piece begins in the original file. The file itself stays whole.
type TranscriptChunk struct {
	StartMs int    `json:"start_ms"`
	Text    string `json:"text"`
}

// TimelineAxis is one thread. Its name is the event name, and the whole axis is one long post.
type TimelineAxis struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TimelineCard is one moment on an axis. Title is the colloquial line. Body is the original words.
type TimelineCard struct {
	ID           string    `json:"id"`
	AxisID       string    `json:"axis_id"`
	EvidenceID   string    `json:"evidence_id"`
	Title        string    `json:"title"`
	TitleEdited  bool      `json:"title_edited,omitempty"`
	EventName    string    `json:"event_name"`
	Place        string    `json:"place,omitempty"`
	Body         string    `json:"body"`
	ImagePath    string    `json:"image_path,omitempty"`
	ChunkStartMs int       `json:"chunk_start_ms,omitempty"`
	CapturedAt   time.Time `json:"captured_at"`
	Seq          int       `json:"seq"`
}

// PortraitSpan is one original-word excerpt chosen for a portrait. Titles and summaries stay out.
type PortraitSpan struct {
	ID     string `json:"id"`
	AxisID string `json:"axis_id"`
	Text   string `json:"text"`
}

// CardGapDIP is the vertical gap between two moments.
// Under 7 days is 16, 7 is 48, 14 is 96, 30 is 128, and it stops growing after that.
func CardGapDIP(newer, older time.Time) float32 {
	d := newer.Sub(older)
	if d < 0 {
		d = -d
	}
	switch {
	case d >= 30*24*time.Hour:
		return 128
	case d >= 14*24*time.Hour:
		return 96
	case d >= 7*24*time.Hour:
		return 48
	default:
		return 16
	}
}

// SectionTitle is the long-post heading: time and place, or time and the event name when place is empty.
func (c TimelineCard) SectionTitle() string {
	when := c.CapturedAt.Format("1月2日 15:04")
	if place := strings.TrimSpace(c.Place); place != "" {
		return when + " · " + place
	}
	if event := strings.TrimSpace(c.EventName); event != "" {
		return when + " · " + event
	}
	return when
}

// SameAxisName reports whether two event names are the same thread.
func SameAxisName(a, b string) bool {
	return compactAxisName(a) != "" && compactAxisName(a) == compactAxisName(b)
}

func compactAxisName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// OrderAxesRecentFirst sorts a copy with the most recently updated axis first.
func OrderAxesRecentFirst(axes []TimelineAxis) []TimelineAxis {
	out := append([]TimelineAxis(nil), axes...)
	for i := 1; i < len(out); i++ {
		j := i
		for j > 0 && axisBefore(out[j], out[j-1]) {
			out[j], out[j-1] = out[j-1], out[j]
			j--
		}
	}
	return out
}

func axisBefore(a, b TimelineAxis) bool {
	if !a.UpdatedAt.Equal(b.UpdatedAt) {
		return a.UpdatedAt.After(b.UpdatedAt)
	}
	if a.Name != b.Name {
		return a.Name < b.Name
	}
	return a.ID < b.ID
}

// FirstMatchingAxis returns the first axis whose name fuzzy-matches query.
// axes must already be in the order the page lists them.
func FirstMatchingAxis(axes []TimelineAxis, query string) (TimelineAxis, bool) {
	q := compactAxisName(query)
	if q == "" {
		return TimelineAxis{}, false
	}
	for _, axis := range axes {
		name := compactAxisName(axis.Name)
		if name == "" {
			continue
		}
		if strings.Contains(name, q) || runeSubsequence(name, q) {
			return axis, true
		}
	}
	return TimelineAxis{}, false
}

func runeSubsequence(name, query string) bool {
	i := 0
	nr := []rune(name)
	for _, r := range query {
		for i < len(nr) && nr[i] != r {
			i++
		}
		if i >= len(nr) {
			return false
		}
		i++
	}
	return true
}

// CardsOnAxis returns one axis's cards, newest first.
// The same timestamp keeps append order: a later Seq is newer.
func CardsOnAxis(cards []TimelineCard, axisID string) []TimelineCard {
	var out []TimelineCard
	for _, card := range cards {
		if card.AxisID == axisID {
			out = append(out, card)
		}
	}
	for i := 1; i < len(out); i++ {
		j := i
		for j > 0 && cardNewer(out[j], out[j-1]) {
			out[j], out[j-1] = out[j-1], out[j]
			j--
		}
	}
	return out
}

func cardNewer(a, b TimelineCard) bool {
	if !a.CapturedAt.Equal(b.CapturedAt) {
		return a.CapturedAt.After(b.CapturedAt)
	}
	if a.Seq != b.Seq {
		return a.Seq > b.Seq
	}
	return a.ID > b.ID
}

// JoinTranscript concatenates chunks in order. A newline between chunks is the only added whitespace.
// The second return is the rune offset where each chunk starts.
func JoinTranscript(chunks []TranscriptChunk) (string, []int) {
	var b strings.Builder
	starts := make([]int, 0, len(chunks))
	runeAt := 0
	for i, ch := range chunks {
		if i > 0 {
			b.WriteByte('\n')
			runeAt++
		}
		starts = append(starts, runeAt)
		b.WriteString(ch.Text)
		runeAt += utf8.RuneCountInString(ch.Text)
	}
	return b.String(), starts
}

// ChunkStartMs returns the recording offset of the chunk that contains runeAt.
func ChunkStartMs(chunks []TranscriptChunk, runeStarts []int, runeAt int) int {
	startMs := 0
	for i := range chunks {
		if i < len(runeStarts) && runeStarts[i] <= runeAt {
			startMs = chunks[i].StartMs
			continue
		}
		break
	}
	return startMs
}

// TranscriptSpan is one verbatim slice of a transcript.
type TranscriptSpan struct {
	Text    string
	Start   int
	End     int
	StartMs int
}

// CoverTranscript checks that parts tile the transcript in order.
// Gaps may only be whitespace that was already in the transcript.
func CoverTranscript(transcript string, parts []string) ([]TranscriptSpan, error) {
	runes := []rune(transcript)
	pos := 0
	spans := make([]TranscriptSpan, 0, len(parts))
	for _, part := range parts {
		pr := trimSpaceRunes([]rune(part))
		if len(pr) == 0 {
			return nil, errTimelineSplit()
		}
		for pos < len(runes) && unicode.IsSpace(runes[pos]) {
			pos++
		}
		end := pos + len(pr)
		if end > len(runes) || string(runes[pos:end]) != string(pr) {
			return nil, errTimelineSplit()
		}
		spans = append(spans, TranscriptSpan{Text: string(pr), Start: pos, End: end})
		pos = end
	}
	for pos < len(runes) && unicode.IsSpace(runes[pos]) {
		pos++
	}
	if pos != len(runes) {
		return nil, errTimelineSplit()
	}
	if len(spans) == 0 {
		return nil, errTimelineSplit()
	}
	return spans, nil
}

func trimSpaceRunes(rs []rune) []rune {
	i, j := 0, len(rs)
	for i < j && unicode.IsSpace(rs[i]) {
		i++
	}
	for j > i && unicode.IsSpace(rs[j-1]) {
		j--
	}
	return rs[i:j]
}

func errTimelineSplit() error {
	return timelineSplitError{}
}

type timelineSplitError struct{}

func (timelineSplitError) Error() string {
	return "这次没能按原文切开"
}

// StratifiedPortraitSample picks original words evenly from every axis.
// A busy axis does not contribute more excerpts than a quiet one.
func StratifiedPortraitSample(axes []TimelineAxis, cards []TimelineCard) []PortraitSpan {
	var spans []PortraitSpan
	for _, axis := range axes {
		onAxis := CardsOnAxis(cards, axis.ID)
		// Oldest first, so the sample spreads across the thread rather than the latest week.
		for i, j := 0, len(onAxis)-1; i < j; i, j = i+1, j-1 {
			onAxis[i], onAxis[j] = onAxis[j], onAxis[i]
		}
		var usable []TimelineCard
		for _, card := range onAxis {
			if strings.TrimSpace(card.Body) != "" {
				usable = append(usable, card)
			}
		}
		if len(usable) == 0 {
			continue
		}
		indexes := spreadIndexes(len(usable), 3)
		for _, idx := range indexes {
			card := usable[idx]
			spans = append(spans, PortraitSpan{
				ID:     card.ID,
				AxisID: axis.ID,
				Text:   strings.TrimSpace(card.Body),
			})
		}
	}
	return spans
}

func spreadIndexes(n, want int) []int {
	if n <= 0 {
		return nil
	}
	if n <= want {
		out := make([]int, n)
		for i := range out {
			out[i] = i
		}
		return out
	}
	out := []int{0, n / 2, n - 1}
	seen := map[int]bool{}
	var uniq []int
	for _, i := range out {
		if !seen[i] {
			seen[i] = true
			uniq = append(uniq, i)
		}
	}
	return uniq
}
