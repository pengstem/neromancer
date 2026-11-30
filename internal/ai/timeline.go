package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pengstem/neromancer/internal/domain"
)

const splitTimelineSystemPrompt = `你在帮用户把一段刚记下的话按话题切开。切开的是文字，不是录音文件。
每一段必须是原文里连续的原句，一个字都不要改，不要润色，不要省略，也不要调换顺序。拼回去要能盖住全文，段与段之间只允许原文里本来就有的空白。
每段再给一个事件名，它就是这段归进的主题。事件名短、具体、像这件事本身，不要写成公文。
如果给了【已有主题】，这段讲的事和其中某个主题是同一件事，就原样用那个名字；只有确实是新的事才起新名字。
整段只讲一件事时，只返回一段。
再给一句口语标题，只为了让卡片不那么乏味。这句标题不要从原文里挑，也不要复述原文。
必须输出 json，例如：
{"segments":[{"text":"今天把音阶弹顺了。","event_name":"学钢琴","title":"家人们谁懂啊这手终于顺了"}]}`

const timelineAnswerSystemPrompt = `你在跟用户聊天，看的是他各条时间线上的原话。
用口语回答这一次问题。不要标出证据在哪一条、第几段、哪个文件。不要引用编号。
生成的卡片标题、摘要和方案都不是原话，回答时不要拿它们当事实。
必须输出 json，例如：{"answer":"钢琴这边可以先把已经顺的音阶留住，下一小步只加一个新调。"}`

const portraitSystemPrompt = `你在用用户自己的原话写一段人物画像。必须用户这次明确允许才写，这一次是允许了的。
材料是按每条线抽的原话，忙的那条线不会比安静的那条更多。不要只写成最近最忙的一件事，也不要把同一件事换个说法再说一遍。
不要把生成的标题、摘要或方案写进画像。正文里不要出现编号。
used_span_ids 必须原样列出下面给你的每一个 span_id，漏一个这次就作废。
必须输出 json，例如：{"portrait":"你做事喜欢先把一件小事练顺，再肯换下一件。","used_span_ids":["card_1","card_2"]}`

// TimelineSegment is one topic slice ready to become a card.
type TimelineSegment struct {
	Text         string
	EventName    string
	Title        string
	Start        int
	End          int
	ChunkStartMs int
}

// SplitTimeline asks for topic slices and keeps only a split that still tiles the original text.
//
// known lists the topics the user already has. When a segment is about one of
// them the model reuses that exact name, so the same thing never ends up
// under two near-identical topics.
func (c *Client) SplitTimeline(ctx context.Context, transcript string, chunks []domain.TranscriptChunk, known ...string) ([]TimelineSegment, error) {
	if strings.TrimSpace(transcript) == "" {
		return nil, fmt.Errorf("这段还没有文字，切不开")
	}
	user := "【全文】\n" + transcript
	if names := compactKnownTopics(known); len(names) > 0 {
		user = "【已有主题】" + strings.Join(names, "、") + "\n" + user
	}
	raw, err := c.chatJSON(ctx, splitTimelineSystemPrompt, user)
	if err != nil {
		return nil, err
	}
	var out struct {
		Segments []struct {
			Text      string `json:"text"`
			EventName string `json:"event_name"`
			Title     string `json:"title"`
		} `json:"segments"`
	}
	if err := decodeJSONFlexible(raw, &out); err != nil {
		return nil, fmt.Errorf("这次没能按原文切开: %w", err)
	}
	parts := make([]string, len(out.Segments))
	for i, seg := range out.Segments {
		parts[i] = seg.Text
	}
	spans, err := domain.CoverTranscript(transcript, parts)
	if err != nil {
		return nil, err
	}
	_, runeStarts := domain.JoinTranscript(chunks)
	segments := make([]TimelineSegment, len(spans))
	for i, span := range spans {
		eventName := strings.TrimSpace(out.Segments[i].EventName)
		title := strings.TrimSpace(out.Segments[i].Title)
		if eventName == "" || title == "" {
			return nil, fmt.Errorf("这次没能按原文切开")
		}
		segments[i] = TimelineSegment{
			Text:         span.Text,
			EventName:    eventName,
			Title:        title,
			Start:        span.Start,
			End:          span.End,
			ChunkStartMs: domain.ChunkStartMs(chunks, runeStarts, span.Start),
		}
	}
	return segments, nil
}

// AnswerTimeline answers one question from original words on every axis.
func (c *Client) AnswerTimeline(ctx context.Context, question string, axes []domain.TimelineAxis, cards []domain.TimelineCard) (string, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return "", fmt.Errorf("先说你想问什么")
	}
	var b strings.Builder
	b.WriteString("【问题】\n")
	b.WriteString(question)
	b.WriteString("\n\n【各条线上的原话】\n")
	wrote := false
	for _, axis := range axes {
		onAxis := domain.CardsOnAxis(cards, axis.ID)
		var lines []string
		for _, card := range onAxis {
			if body := strings.TrimSpace(card.Body); body != "" {
				lines = append(lines, body)
			}
		}
		if len(lines) == 0 {
			continue
		}
		wrote = true
		fmt.Fprintf(&b, "\n轴：%s\n", strings.TrimSpace(axis.Name))
		for _, line := range lines {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	if !wrote {
		return "", fmt.Errorf("还没有你自己的原话，先记一点再问")
	}
	raw, err := c.chatJSON(ctx, timelineAnswerSystemPrompt, b.String())
	if err != nil {
		return "", err
	}
	var out struct {
		Answer string `json:"answer"`
	}
	if err := decodeJSONFlexible(raw, &out); err != nil {
		return "", fmt.Errorf("这次没答上来: %w", err)
	}
	answer := strings.TrimSpace(out.Answer)
	if answer == "" {
		return "", fmt.Errorf("这次没答上来")
	}
	return answer, nil
}

// WritePortrait writes a portrait from a stratified sample of original words.
// used_span_ids must include every sampled span, or the portrait is rejected.
func (c *Client) WritePortrait(ctx context.Context, spans []domain.PortraitSpan) (string, error) {
	if len(spans) == 0 {
		return "", fmt.Errorf("还没有你自己的原话，先记一点再写画像")
	}
	payload, _ := json.Marshal(spans)
	raw, err := c.chatJSON(ctx, portraitSystemPrompt, "【原话样本】\n"+string(payload))
	if err != nil {
		return "", err
	}
	var out struct {
		Portrait    string   `json:"portrait"`
		UsedSpanIDs []string `json:"used_span_ids"`
	}
	if err := decodeJSONFlexible(raw, &out); err != nil {
		return "", fmt.Errorf("这次画像没写完: %w", err)
	}
	if err := portraitUsesEverySpan(spans, out.UsedSpanIDs); err != nil {
		return "", err
	}
	portrait := strings.TrimSpace(out.Portrait)
	if portrait == "" {
		return "", fmt.Errorf("这次画像是空的")
	}
	return portrait, nil
}

func portraitUsesEverySpan(spans []domain.PortraitSpan, used []string) error {
	have := make(map[string]bool, len(used))
	for _, id := range used {
		have[strings.TrimSpace(id)] = true
	}
	axes := map[string]bool{}
	for _, span := range spans {
		if !have[span.ID] {
			return fmt.Errorf("这次画像漏了一条线，没有写上")
		}
		axes[span.AxisID] = true
	}
	if len(axes) == 0 {
		return fmt.Errorf("这次画像漏了一条线，没有写上")
	}
	return nil
}

func compactKnownTopics(known []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, name := range known {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
		if len(out) >= 40 {
			break
		}
	}
	return out
}
