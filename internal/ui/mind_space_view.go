package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

// The Mind Palace (思维宫殿) is where every idea lives. Ideas are grouped one
// way only — by topic — and each topic can be read as cards or as a timeline.

func (a *App) renderArchiveView(c *ui.Context, pushDist, pushThreshold float32) {
	pal := a.Palette()
	phone := a.isPhoneLayout(c)
	_, _, bottomSafe, _ := c.SafeArea()

	ui.Column(c).Key("space_archive_root").Fill().Background(pal.Canvas).Children(func() {
		listPane := func() {
			ui.Column(c).Fill().MinHeight(0).Children(func() {
				a.renderArchiveHeader(c, pal, phone)
				a.renderArchiveTitleAndTabs(c, pal, phone)
				a.renderArchiveBody(c, pal, phone)
			})
		}
		if !phone {
			// Wide desktop: list on the left, the selected idea on the right.
			ui.Row(c).Key("space_archive_split").Grow(1).FillWidth().MinHeight(0).Background(pal.Canvas).Children(func() {
				ui.Box(c).Width(440).FillHeight().Clip().Background(pal.Canvas).
					BorderWidth(0, 1, 0, 0).BorderColor(pal.Border.Alpha(0.7)).
					Children(listPane)
				ui.Box(c).Grow(1).FillHeight().Clip().Background(pal.Card).Children(func() {
					a.renderDetailContent(c)
				})
			})
		} else {
			ui.Column(c).Key("space_archive").Grow(1).FillWidth().MinHeight(0).Clip().Background(pal.Canvas).Children(listPane)
		}

		a.renderArchiveBottomHandle(c, pal, pushDist, pushThreshold, bottomSafe)
	})
}

func (a *App) renderArchiveHeader(c *ui.Context, pal SurfacePalette, phone bool) {
	padX := float32(16)
	if !phone {
		padX = 18
	}

	portalGlow := a.mindPalacePortalPulse(c)
	countFg := pal.InkMuted
	if portalGlow > 0.005 {
		countFg = lerpColor(countFg, ColorVermilion, portalGlow*0.9)
	}

	ui.Row(c).FillWidth().Padding(14, padX, 6, padX).Gap(4).AlignItems(ui.Center).Background(pal.Canvas).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.End).Shrink(1).MinWidth(0).Children(func() {
			ui.Text(c, "思维宫殿").FontSize(FontTitle + 2).Bold().TextColor(pal.Ink).SingleLine()
			ui.Textf(c, "%d 条", len(a.Nodes)).FontSize(FontMeta).FontWeight(600).
				FontFeatures("tnum").Padding(0, 0, 3, 0).
				Scale(1.0+0.08*portalGlow, 1.0+0.08*portalGlow).
				TextColor(countFg).SingleLine()
		})

		ui.Spacer(c).Grow(1)

		if a.ArchiveMode == ArchiveTimeline {
			if GhostIconAction(c, "timeline_ask", IconBubble, "问一句", false).Tooltip("问一句").Clicked() {
				mygo.Haptics.Selection()
				a.openTimelineDrawer()
			}
		}
		if GhostIconAction(c, "archive_search_btn", IconSearch, "搜索宫殿", a.ArchiveSearchOpen).
			Tooltip("搜索宫殿").Clicked() {
			mygo.Haptics.Selection()
			a.ArchiveSearchOpen = !a.ArchiveSearchOpen
		}
		addBtn := GhostIconAction(c, "archive_quick_add_btn", IconPlus, "随手记一笔", false).
			Bind(&a.ArchiveAddHandle).Tooltip("随手记一笔")
		if addBtn.Clicked() {
			mygo.Haptics.Light()
			a.closeOrbDials()
			a.openCaptureModal(1, a.ArchiveAddHandle.Bounds(c))
		}
		if GhostIconAction(c, "archive_settings_btn", IconSettings, "设置", false).
			Tooltip("设置").Clicked() {
			mygo.Haptics.Selection()
			a.SettingsModalOpen = true
		}
	})
}

// renderArchiveBottomHandle is the quiet grabber that leads back up to the
// dashboard. It only speaks while the user is actually pulling.
func (a *App) renderArchiveBottomHandle(c *ui.Context, pal SurfacePalette, pushDist, pushThreshold, bottomSafe float32) {
	progress := float32(0)
	if pushThreshold > 0 {
		progress = min(float32(1), max(float32(0), pushDist/pushThreshold))
	}
	ready := pushDist >= pushThreshold && pushThreshold > 0

	label := ""
	if ready {
		label = "松手回到主页看板"
	} else if pushDist > 6 {
		label = "继续上拉"
	}

	fg := pal.InkMuted
	grabberCol := pal.InkMuted.Alpha(0.35 + 0.35*progress)
	if ready {
		fg = ColorVermilion
		grabberCol = ColorVermilion.Alpha(0.78)
	}

	ui.Row(c).FillWidth().Justify(ui.Center).Padding(0, 16, bottomSafe, 16).Background(pal.Canvas).Children(func() {
		bar := ui.ButtonBase(c).Key("archive_back_home").
			MinWidth(136).
			Padding(12, 24, 12, 24).
			Radius(RadiusPill).
			Background(ui.Transparent).
			Cursor(ui.CursorPointer).
			Label("回到主页看板")
		mobile.Ink(bar)
		bar.OnClick(func() {
			mygo.Haptics.Selection()
			a.returnToDashboard()
		}).Children(func() {
			ui.Column(c).AlignItems(ui.Center).Gap(5).Children(func() {
				if label != "" {
					ui.Text(c, label).FontSize(FontCaption).FontWeight(600).TextColor(fg).SingleLine()
				}
				ui.Box(c).Width(40 + 12*progress).Height(4).Radius(2).Background(grabberCol)
			})
		})
	})
}

func (a *App) renderArchiveTitleAndTabs(c *ui.Context, pal SurfacePalette, phone bool) {
	winW, _ := c.Size()
	padX := float32(16)
	if !phone {
		padX = 20
	}

	q := strings.TrimSpace(a.SearchQuery)
	showSearch := a.ArchiveSearchOpen || q != ""

	ui.Column(c).FillWidth().Padding(4, padX, 10, padX).Gap(10).Children(func() {
		if showSearch {
			RenderSearchBar(c, pal, "arch_search", "搜想法、原话或主题…", "搜索想法", &a.SearchQuery)
		}

		maxInline := 3
		if phone && winW > 0 && winW < 385 {
			maxInline = 2
		}
		inline := a.buildInlineTopics(maxInline)
		overflowCount := max(0, len(a.Topics)-len(inline))

		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			a.renderTopicChip(c, pal, "arch_topic_all", "全部", nil, a.ActiveTopic == "", func() {
				a.ActiveTopic = ""
				a.ArchiveTagDrawerOpen = false
			})
			for _, tp := range inline {
				topic := tp
				active := domain.SameAxisName(a.ActiveTopic, topic.Name)
				dot := ColorsForTheme(topic.Theme).Mid
				a.renderTopicChip(c, pal, "arch_topic_"+topic.Name, topic.Name, &dot, active, func() {
					if active {
						a.ActiveTopic = ""
					} else {
						a.ActiveTopic = topic.Name
					}
					a.ArchiveTagDrawerOpen = false
				})
			}

			ui.Spacer(c).Grow(1)

			if overflowCount > 0 || a.ArchiveTagDrawerOpen {
				label := fmt.Sprintf("+%d", overflowCount)
				if a.ArchiveTagDrawerOpen {
					label = "收起"
				}
				if GhostTextAction(c, "arch_more_tags_btn", IconSliders, label).Label("展开全部主题").Clicked() {
					mygo.Haptics.Selection()
					a.ArchiveTagDrawerOpen = !a.ArchiveTagDrawerOpen
				}
			}
		})

		if tag := cleanTagLabel(a.ActiveTag); tag != "" {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "只看带「"+tag+"」的").FontSize(FontMeta).TextColor(pal.InkSecondary).SingleLine()
				if GhostIconAction(c, "arch_clear_tag", IconClose, "不再只看这个标签", false).Size(24, 24).Clicked() {
					a.ActiveTag = ""
				}
			})
		}

		if a.ArchiveTagDrawerOpen {
			a.renderTopicDrawer(c, pal)
		}
	})
}

// buildInlineTopics picks the few most recent topics that fit on one line,
// always keeping the selected one visible.
func (a *App) buildInlineTopics(maxInline int) []service.Topic {
	var out []service.Topic
	totalRunes := 0
	for _, tp := range a.Topics {
		if len(out) >= maxInline {
			break
		}
		rc := utf8.RuneCountInString(tp.Name)
		if len(out) >= 1 && totalRunes+rc > 15 {
			break
		}
		out = append(out, tp)
		totalRunes += rc
	}
	if a.ActiveTopic == "" {
		return out
	}
	for _, tp := range out {
		if domain.SameAxisName(tp.Name, a.ActiveTopic) {
			return out
		}
	}
	for _, tp := range a.Topics {
		if domain.SameAxisName(tp.Name, a.ActiveTopic) {
			if len(out) == 0 {
				return []service.Topic{tp}
			}
			out[len(out)-1] = tp
			return out
		}
	}
	return out
}

func (a *App) renderTopicDrawer(c *ui.Context, pal SurfacePalette) {
	StyleSurfaceCard(
		ui.Column(c).Key("arch_tag_drawer").FillWidth().Padding(12, 14).Gap(10),
		pal,
	).Children(func() {
		SectionEyebrow(c, pal, "全部主题", false)
		if len(a.Topics) == 0 {
			ui.Text(c, "还没有主题").FontSize(FontMeta).TextColor(pal.InkMuted)
			return
		}
		ui.Scroll(c).FillWidth().MaxHeight(220).Children(func() {
			ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
				for _, tp := range a.Topics {
					topic := tp
					active := domain.SameAxisName(a.ActiveTopic, topic.Name)
					dot := ColorsForTheme(topic.Theme).Mid
					a.renderTopicChipCount(c, pal, "drawer_topic_"+topic.Name, topic.Name, topic.Count, &dot, active, func() {
						if active {
							a.ActiveTopic = ""
						} else {
							a.ActiveTopic = topic.Name
						}
						a.ArchiveTagDrawerOpen = false
					})
				}
			})
		})
	})
}

func (a *App) renderTopicChip(c *ui.Context, pal SurfacePalette, key, label string, dot *ui.Color, active bool, onTap func()) {
	a.renderTopicChipCount(c, pal, key, label, -1, dot, active, onTap)
}

// renderTopicChipCount draws one topic filter. The theme colour shows only as
// a small dot so a row of topics stays calm.
func (a *App) renderTopicChipCount(c *ui.Context, pal SurfacePalette, key, label string, count int, dot *ui.Color, active bool, onTap func()) {
	bg := pal.Card
	fg := pal.InkSecondary
	weight := 500
	if active {
		bg = pal.Ink
		fg = pal.Card
		weight = 600
	}
	pill := ui.ButtonBase(c).Key(key).
		Padding(6, 12).Radius(RadiusPill).Gap(6).AlignItems(ui.Center).Shrink(0).
		Background(bg).Cursor(ui.CursorPointer).Label(label)
	if !active {
		pill.Border(1, pal.Border)
	}
	mobile.Ink(pill)
	pill.OnClick(func() {
		mygo.Haptics.Selection()
		onTap()
	}).Children(func() {
		if dot != nil {
			col := *dot
			if active {
				col = pal.Card
			}
			ui.Box(c).Size(6, 6).Radius(3).Background(col).Shrink(0)
		}
		ui.Text(c, label).FontSize(FontMeta + 0.5).FontWeight(weight).TextColor(fg).SingleLine()
		if count >= 0 {
			cnt := pal.InkMuted
			if active {
				cnt = pal.Card.Alpha(0.7)
			}
			ui.Textf(c, "%d", count).FontSize(FontCaption).FontFeatures("tnum").TextColor(cnt).SingleLine()
		}
	})
}

func (a *App) renderArchiveBody(c *ui.Context, pal SurfacePalette, phone bool) {
	switch a.ArchiveMode {
	case ArchiveTimeline:
		a.renderArchiveTimeline(c, pal, phone)
	default:
		a.renderArchiveCards(c, pal, phone)
	}
}

func (a *App) renderArchiveEmpty(c *ui.Context, pal SurfacePalette, msg string) {
	ui.Column(c).FillWidth().Padding(48, 16).Center().Gap(12).Children(func() {
		ui.Icon(c, IconBulb).Size(22, 22).TextColor(pal.InkMuted)
		ui.Text(c, msg).FontSize(FontBody).TextColor(pal.InkSecondary)
		if a.ActiveTopic != "" || a.ActiveTag != "" || strings.TrimSpace(a.SearchQuery) != "" {
			if PillAction(c, "arch_reset_filter", nil, "看全部", false).Clicked() {
				a.ActiveTopic = ""
				a.ActiveTag = ""
				a.SearchQuery = ""
			}
		}
	})
}

func (a *App) renderArchiveCards(c *ui.Context, pal SurfacePalette, phone bool) {
	filtered := a.filteredArchiveNodes()

	ui.Box(c).Key("archive_cards_wrap").Grow(1).FillWidth().MinHeight(0).Children(func() {
		ui.Scroll(c).Key("archive_cards_scroll").TrackScroll(&a.ArchiveScroll).Fill().
			HandleInput(func(ev ui.InputEvent) bool {
				return a.handleSpaceBoundaryScroll(ev, SpaceDashboard, a.ArchiveScroll.Y >= a.ArchiveScroll.MaxY-1)
			}).
			Children(func() {
				ui.Column(c).FillWidth().Padding(2, 16, 96, 16).Gap(12).Children(func() {
					if len(filtered) == 0 {
						a.renderArchiveEmpty(c, pal, "还没有对得上的想法")
						return
					}
					for _, node := range filtered {
						a.renderIdeaCard(c, pal, node, phone)
					}
				})
			})

		ui.Box(c).Absolute().Left(0).Right(0).Bottom(0).Height(42).PassThrough().
			LinearGradient(ui.LinearGradient{
				From:  pal.Canvas.Alpha(0.0),
				To:    pal.Canvas,
				Angle: 180,
				Oklab: true,
			})
	})
}

// renderIdeaCard shows an idea the way the user will remember it: its title,
// then their own words, then what kind of note it was and when.
func (a *App) renderIdeaCard(c *ui.Context, pal SurfacePalette, n domain.IdeaNode, phone bool) {
	orbPal := ColorsForTheme(n.Theme)
	isSel := !phone && n.ID == a.SelectedID
	ev, hasEv := a.LatestEvidence[n.ID]

	quote := strings.TrimSpace(ev.RawText)
	if quote == "" {
		quote = strings.TrimSpace(n.ConversationalSummary)
	}

	card := StyleSurfaceCard(
		ui.ButtonBase(c).Key("arch_card_"+n.ID).FillWidth().Padding(16, 18),
		pal,
	).Cursor(ui.CursorPointer).Label(n.Title)
	if isSel {
		card.Background(orbPal.CardTint).Border(1.5, orbPal.Mid.Alpha(0.45))
	}
	mobile.Ink(card)
	card.OnClick(func() {
		mygo.Haptics.Selection()
		a.SelectNode(n.ID)
		if phone {
			a.DetailSheetOpen = true
		}
	}).Children(func() {
		ui.Column(c).FillWidth().Gap(9).Children(func() {
			ui.Row(c).FillWidth().Gap(9).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Padding(3, 0, 0, 0).Shrink(0).Children(func() {
					ui.Icon(c, SVGForIconKey(domain.ResolveIdeaIconKey(n))).Size(17, 17).TextColor(orbPal.Mid)
				})
				ui.Text(c, n.Title).FontSize(FontCardTitle).Bold().LineHeight(1.36).
					TextColor(pal.Ink).Grow(1).MinWidth(0).MaxLines(2)
			})

			if quote != "" {
				ui.Text(c, quote).FontSize(FontBody).LineHeight(1.6).
					TextColor(pal.InkSecondary).MaxLines(2)
			}

			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Padding(2, 0, 0, 0).Children(func() {
				if hasEv {
					ic, label := detailModalityMeta(ev.Modality)
					ui.Icon(c, ic).Size(12, 12).TextColor(pal.InkMuted).Shrink(0)
					if ev.DurationMs > 0 {
						label = fmt.Sprintf("%s %s", label, formatClipDuration(ev.DurationMs))
					}
					ui.Text(c, label).FontSize(FontCaption).TextColor(pal.InkMuted).SingleLine().Shrink(0)
				}
				if a.ActiveTopic == "" {
					ui.Text(c, "·").FontSize(FontCaption).TextColor(pal.InkMuted).Shrink(0)
					ui.Text(c, domain.ResolveIdeaFolder(n)).FontSize(FontCaption).TextColor(pal.InkMuted).
						SingleLine().Shrink(1).MinWidth(0)
				}
				if cnt := a.EvCounts[n.ID]; cnt > 1 {
					ui.Text(c, "·").FontSize(FontCaption).TextColor(pal.InkMuted).Shrink(0)
					ui.Textf(c, "%d 段原话", cnt).FontSize(FontCaption).TextColor(pal.InkMuted).SingleLine().Shrink(0)
				}
				ui.Spacer(c).Grow(1)
				ui.Text(c, formatChineseShortDate(n.UpdatedAt)).FontSize(FontCaption).FontFeatures("tnum").
					TextColor(pal.InkMuted).SingleLine().Shrink(0)
			})
		})
	})
}

func (a *App) filteredArchiveNodes() []domain.IdeaNode {
	q := strings.ToLower(strings.TrimSpace(a.SearchQuery))
	activeTag := cleanTagLabel(a.ActiveTag)
	topic := strings.TrimSpace(a.ActiveTopic)
	if activeTag == "" && q == "" && topic == "" {
		return a.Nodes
	}
	// An idea belongs to a topic when it is filed there, or when a slice of
	// one of its long captures was split into that topic.
	inTopic := map[string]bool{}
	if topic != "" {
		for _, m := range a.topicMoments(topic) {
			inTopic[m.NodeID] = true
		}
	}
	var out []domain.IdeaNode
	for _, n := range a.Nodes {
		if topic != "" && !inTopic[n.ID] && !domain.SameAxisName(domain.ResolveIdeaFolder(n), topic) {
			continue
		}
		if activeTag != "" && !nodeHasTag(n, activeTag) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(n.Title + " " + domain.ResolveIdeaFolder(n) + " " + n.Visual.Caption + " " +
				n.ConversationalSummary + " " + a.LatestEvidence[n.ID].RawText + " " + strings.Join(n.Tags, " "))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, n)
	}
	return out
}

func mindOrbSurface(pal SurfacePalette, theme domain.OrbTheme) (tintBg, badgeBg, badgeText ui.Color) {
	orbPal := ColorsForTheme(theme)
	return orbPal.CardTint, orbPal.BadgeBg, orbPal.BadgeText
}

func formatChineseShortDate(t time.Time) string {
	if t.IsZero() {
		return "刚刚"
	}
	return fmt.Sprintf("%d月%d日", t.Month(), t.Day())
}

func formatClipDuration(ms int) string {
	sec := (ms + 500) / 1000
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}
