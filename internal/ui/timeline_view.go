package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

// The timeline is the Mind Palace's second way of looking at a topic: the
// same ideas as the cards, laid out by when they happened. Each moment is one
// capture, or one slice of a long capture that talked about several things.

var timelineQuestions = []string{
	"我下一步可以怎么学",
	"我接下来的任务有哪些",
	"我前面的学习方法有什么问题",
}

// topicMoments returns the cached moments of topic (empty = every topic).
func (a *App) topicMoments(topic string) []service.TopicMoment {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return a.Moments
	}
	var out []service.TopicMoment
	for _, m := range a.Moments {
		if domain.SameAxisName(m.Topic, topic) {
			out = append(out, m)
		}
	}
	return out
}

// visibleMoments applies the palace's tag and search filters to the timeline.
func (a *App) visibleMoments() []service.TopicMoment {
	moments := a.topicMoments(a.ActiveTopic)
	q := strings.ToLower(strings.TrimSpace(a.SearchQuery))
	tag := cleanTagLabel(a.ActiveTag)
	if q == "" && tag == "" {
		return moments
	}
	var out []service.TopicMoment
	for _, m := range moments {
		node := a.NodeByID[m.NodeID]
		if tag != "" && !nodeHasTag(node, tag) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(m.Title + " " + m.Body + " " + m.Topic + " " + strings.Join(node.Tags, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, m)
	}
	return out
}

func (a *App) openTimelinePost(m service.TopicMoment) {
	a.TimelineOpen = true
	a.TimelinePostOpen = true
	a.TimelinePostTopic = m.Topic
	a.TimelineFocusCardID = m.ID
	a.TimelinePostScroll.Y = 0
}

func (a *App) closeTimeline() {
	a.flushTitleDrafts()
	a.TimelineOpen = false
	a.TimelinePostOpen = false
	a.TimelineDrawerOpen = false
	a.TimelinePortraitAsk = false
}

func (a *App) openTimelineDrawer() {
	if a.TimelinePortrait == "" && a.Deps.Timeline != nil {
		a.TimelinePortrait = a.Deps.Timeline.LatestPortrait()
	}
	a.TimelineOpen = true
	a.TimelineDrawerOpen = true
}

// renderArchiveTimeline draws the timeline inside the Mind Palace body.
func (a *App) renderArchiveTimeline(c *ui.Context, pal SurfacePalette, phone bool) {
	moments := a.visibleMoments()
	padX := float32(16)
	ui.Box(c).Key("archive_timeline_wrap").Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Scroll(c).Key("timeline_axis_scroll").Fill().TrackScroll(&a.TimelineScroll).
			HandleInput(func(ev ui.InputEvent) bool {
				return a.handleSpaceBoundaryScroll(ev, SpaceDashboard, a.TimelineScroll.Y >= a.TimelineScroll.MaxY-1)
			}).
			Children(func() {
				ui.Column(c).FillWidth().Padding(10, padX, 96, padX).Children(func() {
					if len(moments) == 0 {
						a.renderArchiveEmpty(c, pal, "这里还没有记录")
						return
					}
					for i, m := range moments {
						if i > 0 {
							gap := domain.CardGapDIP(moments[i-1].CapturedAt, m.CapturedAt)
							ui.Row(c).Key("tl_gap_" + m.ID).FillWidth().Height(gap).Children(func() {
								ui.Box(c).Grow(1)
								ui.Box(c).Width(1.5).FillHeight().Background(pal.Border)
								ui.Box(c).Grow(1)
							})
						}
						a.renderTimelineRow(c, pal, m, i)
					}
				})
			})
		ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(42).PassThrough().
			LinearGradient(ui.LinearGradient{From: pal.Canvas.Alpha(0), To: pal.Canvas, Angle: 180, Oklab: true})
	})
}

func (a *App) renderTimelineRow(c *ui.Context, pal SurfacePalette, m service.TopicMoment, index int) {
	left := index%2 == 0
	dotCol := ColorsForTheme(a.NodeByID[m.NodeID].Theme).Mid
	stamp := func(alignEnd bool) {
		col := ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Padding(0, 10)
		if alignEnd {
			col.AlignItems(ui.End)
		}
		col.Children(func() {
			ui.Text(c, formatChineseShortDate(m.CapturedAt)).FontSize(FontMeta).FontWeight(600).
				FontFeatures("tnum").TextColor(pal.InkSecondary).SingleLine()
			if a.ActiveTopic == "" {
				ui.Text(c, m.Topic).FontSize(FontCaption).TextColor(pal.InkMuted).SingleLine()
			}
		})
	}
	ui.Row(c).Key("tl_row_" + m.ID).FillWidth().AlignItems(ui.Center).Children(func() {
		if left {
			ui.Box(c).Grow(1).Basis(0).MinWidth(0).Children(func() { a.renderTimelineFace(c, pal, m) })
			ui.Box(c).Size(9, 9).Radius(4.5).Background(dotCol).Border(2, pal.Canvas).Shrink(0)
			stamp(false)
			return
		}
		stamp(true)
		ui.Box(c).Size(9, 9).Radius(4.5).Background(dotCol).Border(2, pal.Canvas).Shrink(0)
		ui.Box(c).Grow(1).Basis(0).MinWidth(0).Children(func() { a.renderTimelineFace(c, pal, m) })
	})
}

// renderTimelineFace is one picture plus one plain sentence. Without a
// picture the sentence itself becomes the picture, set large on paper.
func (a *App) renderTimelineFace(c *ui.Context, pal SurfacePalette, m service.TopicMoment) {
	btn := StyleSurfaceCard(ui.ButtonBase(c).Key("tl_card_"+m.ID).FillWidth().Clip(), pal).
		Cursor(ui.CursorPointer).Label(m.Title)
	mobile.Ink(btn)
	btn.OnClick(func() {
		mygo.Haptics.Selection()
		a.openTimelinePost(m)
	}).Children(func() {
		if src := a.loadCachedImage(m.ImagePath); src != nil {
			ui.Image(c, src).FillWidth().Height(108).Fit(ui.Cover)
			ui.Text(c, m.Title).FontSize(FontBody).FontWeight(600).LineHeight(1.42).TextColor(pal.Ink).
				Padding(9, 12, 11, 12).MaxLines(3)
			return
		}
		ui.Text(c, m.Title).FontSize(FontCardTitle+1).FontWeight(600).LineHeight(1.4).TextColor(pal.Ink).
			Padding(16, 14).MaxLines(4)
	})
}

// renderTimeline draws the full-page post for one topic (opened from a
// moment) and the ask-a-question drawer. The axis itself lives in the palace.
func (a *App) renderTimeline(c *ui.Context) {
	if !a.TimelineOpen {
		return
	}
	pal := a.Palette()
	if a.TimelinePostOpen {
		top, _, bottom, _ := c.SafeArea()
		ui.Column(c).Key("timeline_page").Absolute().Fill().ZIndex(80).Background(pal.Canvas).Children(func() {
			a.renderTimelinePost(c, pal, top, bottom)
		})
	}
	a.renderTimelineDrawer(c, pal)
	if !a.TimelinePostOpen && !a.TimelineDrawerOpen {
		a.TimelineOpen = false
	}
}

func (a *App) renderTimelinePost(c *ui.Context, pal SurfacePalette, top, bottom float32) {
	a.maybeScrollToTimelineCard(c)
	title := strings.TrimSpace(a.TimelinePostTopic)
	if title == "" {
		title = "这一篇"
	}
	moments := a.topicMoments(a.TimelinePostTopic)
	ui.Column(c).Fill().Padding(top+12, 16, bottom+12, 16).Gap(12).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			if GhostIconAction(c, "timeline_back", IconChevronLeft, "回到时间线", false).Clicked() {
				a.closeTimeline()
			}
			ui.Text(c, title).FontSize(FontTitle).Bold().TextColor(pal.Ink).Grow(1).MinWidth(0).SingleLine()
		})
		ui.Scroll(c).Key("timeline_post_scroll").Grow(1).FillWidth().MinHeight(0).TrackScroll(&a.TimelinePostScroll).Children(func() {
			ui.Column(c).FillWidth().Gap(26).Padding(6, 4, 24, 4).Children(func() {
				for _, m := range moments {
					a.renderTimelineSection(c, pal, m)
				}
			})
		})
	})
}

func (a *App) maybeScrollToTimelineCard(c *ui.Context) {
	id := a.TimelineFocusCardID
	if id == "" {
		return
	}
	section := a.timelineSectionHandle(id).Bounds(c)
	viewport := a.TimelinePostScroll.Bounds(c)
	if section.H <= 0 || viewport.H <= 0 {
		return
	}
	y := a.TimelinePostScroll.Y + (section.Y - viewport.Y)
	if y < 0 {
		y = 0
	}
	a.TimelinePostScroll.ScrollTo(0, y, ui.Animation{Duration: 280 * time.Millisecond})
	a.TimelineFocusCardID = ""
}

func (a *App) timelineSectionHandle(id string) *ui.Handle {
	if a.TimelineSectionHandles == nil {
		a.TimelineSectionHandles = map[string]*ui.Handle{}
	}
	if a.TimelineSectionHandles[id] == nil {
		a.TimelineSectionHandles[id] = &ui.Handle{}
	}
	return a.TimelineSectionHandles[id]
}

func momentSectionTitle(m service.TopicMoment) string {
	when := m.CapturedAt.Format("1月2日 15:04")
	if place := strings.TrimSpace(m.Place); place != "" {
		return when + " · " + place
	}
	return when
}

// renderTimelineSection is one entry of the post: when and where, the
// card's sentence (editable for split slices), then the user's own words.
func (a *App) renderTimelineSection(c *ui.Context, pal SurfacePalette, m service.TopicMoment) {
	ui.Column(c).Key("tl_section_" + m.ID).Bind(a.timelineSectionHandle(m.ID)).FillWidth().Gap(8).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			SectionEyebrow(c, pal, momentSectionTitle(m), false).Grow(1)
			if GhostIconAction(c, "tl_jump_"+m.ID, IconArchive, "看原始记录", false).Size(28, 28).Clicked() {
				a.openTimelineEvidence(m)
			}
		})
		if m.CardID != "" {
			ui.TextInputBase(c.Key("tl_title_"+m.ID), a.cardTitlePtr(m.CardID, m.Title)).
				FontSize(FontCardTitle).FontWeight(600).
				TextColor(pal.Ink).
				Placeholder("卡片上的那句").
				Label("卡片上的那句").
				FillWidth()
		} else {
			ui.Text(c, m.Title).FontSize(FontCardTitle).FontWeight(600).TextColor(pal.Ink)
		}
		if strings.TrimSpace(m.Body) != "" {
			ui.Text(c, m.Body).FontSize(FontBody + 1).LineHeight(1.72).TextColor(pal.Ink)
		}
	})
}

func (a *App) cardTitlePtr(cardID, title string) *string {
	if a.TimelineTitlePtrs == nil {
		a.TimelineTitlePtrs = map[string]*string{}
	}
	if p := a.TimelineTitlePtrs[cardID]; p != nil {
		return p
	}
	text := title
	a.TimelineTitlePtrs[cardID] = &text
	return a.TimelineTitlePtrs[cardID]
}

func (a *App) flushTitleDrafts() {
	if a.Deps.Timeline == nil {
		return
	}
	changed := false
	byID := make(map[string]domain.TimelineCard, len(a.TimelineCards))
	for _, card := range a.TimelineCards {
		byID[card.ID] = card
	}
	for id, text := range a.TimelineTitlePtrs {
		if text == nil {
			continue
		}
		if strings.TrimSpace(*text) == byID[id].Title {
			continue
		}
		if err := a.Deps.Timeline.RenameCard(id, *text); err == nil {
			changed = true
		}
	}
	a.TimelineTitlePtrs = nil
	if changed {
		_ = a.ReloadVault()
	}
}

func (a *App) openTimelineEvidence(m service.TopicMoment) {
	a.flushTitleDrafts()
	if m.NodeID != "" {
		a.SelectNode(m.NodeID)
	}
	a.FocusEvidenceID = m.EvidenceID
	a.EvidenceModalOpen = true
}

func (a *App) renderTimelineDrawer(c *ui.Context, pal SurfacePalette) {
	sheetBg := pal.Card
	mobile.Sheet(c, &a.TimelineDrawerOpen, mobile.SheetOptions{
		Detents:    []float32{0.78, 0.5},
		Background: &sheetBg,
		Label:      "问一句",
	}, func() {
		ui.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Padding(14, 18, 16, 18).Gap(12).Children(func() {
			RenderSheetHeader(c, pal, SheetHeaderProps{
				Icon:     IconBubble,
				Title:    "问一句",
				Subtitle: "它会读你所有主题里的原话来回答",
				CloseKey: "timeline_drawer_close",
				OnClose: func() {
					a.TimelineDrawerOpen = false
					a.TimelinePortraitAsk = false
				},
			})
			ui.Scroll(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(10).Children(func() {
					for i, question := range timelineQuestions {
						q := question
						btn := ui.ButtonBase(c).Key(fmt.Sprintf("tl_q_%d", i)).
							FillWidth().Padding(11, 14).Radius(RadiusControl).
							Background(pal.SoftPanel).AlignItems(ui.Start).
							Cursor(ui.CursorPointer).Label(q)
						mobile.Ink(btn)
						btn.OnClick(func() {
							a.askTimeline(q)
						}).Children(func() {
							ui.Text(c, q).FontSize(FontBody).TextColor(pal.Ink)
						})
					}
					ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Padding(4, 0, 0, 0).Children(func() {
						ui.Box(c).Grow(1).MinWidth(0).Padding(9, 12).Radius(RadiusControl).
							Background(pal.Card).Border(1, pal.Border).Children(func() {
							ui.TextInputBase(c.Key("timeline_chat_draft"), &a.TimelineChatDraft).
								Placeholder("或者自己问").
								PlaceholderColor(pal.InkMuted).
								TextColor(pal.Ink).
								FontSize(FontBody).
								Label("自己问").
								FillWidth()
						})
						if PillAction(c, "timeline_chat_send", nil, "发送", true).Clicked() {
							a.askTimeline(a.TimelineChatDraft)
						}
					})
					if strings.TrimSpace(a.TimelineChatAnswer) != "" {
						ui.Text(c, a.TimelineChatAnswer).FontSize(FontBody).LineHeight(1.65).TextColor(pal.Ink).Padding(4, 2)
					}
					ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.75))
					a.renderTimelinePortraitAsk(c, pal)
				})
			})
		})
	})
}

func (a *App) renderTimelinePortraitAsk(c *ui.Context, pal SurfacePalette) {
	ui.Text(c, "画像不会自己写。要写的话，只用你在各个主题里说过的原话。").
		FontSize(FontMeta).LineHeight(1.5).TextColor(pal.InkSecondary)
	if strings.TrimSpace(a.TimelinePortrait) != "" && !a.TimelinePortraitAsk {
		ui.Text(c, a.TimelinePortrait).FontSize(FontBody).LineHeight(1.65).TextColor(pal.Ink)
	}
	if !a.TimelinePortraitAsk {
		if PillAction(c, "timeline_portrait_open", nil, "写一段画像", false).Clicked() {
			a.TimelinePortraitAsk = true
		}
		return
	}
	ui.Text(c, "用你各个主题里的原话，写一段画像？").FontSize(FontBody).TextColor(pal.Ink)
	ui.Row(c).Gap(8).Children(func() {
		if PillAction(c, "timeline_portrait_allow", nil, "允许", true).Clicked() {
			a.TimelinePortraitAsk = false
			a.writeTimelinePortrait()
		}
		if PillAction(c, "timeline_portrait_skip", nil, "先不用", false).Clicked() {
			a.TimelinePortraitAsk = false
		}
	})
}

func (a *App) askTimeline(question string) {
	question = strings.TrimSpace(question)
	if question == "" {
		return
	}
	if a.Deps.Timeline == nil {
		a.setErrorBanner("时间线还没准备好")
		return
	}
	a.TimelineChatDraft = ""
	a.RunAsync("正在翻你的记录…", func(ctx context.Context) error {
		answer, err := a.Deps.Timeline.Answer(ctx, question)
		if err != nil {
			return err
		}
		a.Dispatch(func() { a.TimelineChatAnswer = answer })
		return nil
	})
}

func (a *App) writeTimelinePortrait() {
	if a.Deps.Timeline == nil {
		a.setErrorBanner("时间线还没准备好")
		return
	}
	a.RunAsync("正在用你的原话写画像…", func(ctx context.Context) error {
		portrait, err := a.Deps.Timeline.WritePortrait(ctx, true)
		if err != nil {
			return err
		}
		a.Dispatch(func() { a.TimelinePortrait = portrait })
		return nil
	})
}

func nodeHasTag(n domain.IdeaNode, tag string) bool {
	for _, t := range n.Tags {
		if cleanTagLabel(t) == tag {
			return true
		}
	}
	return false
}
