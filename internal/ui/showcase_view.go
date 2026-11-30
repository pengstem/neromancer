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
)

func (a *App) renderDashboardView(c *ui.Context, pullDist, pullThreshold float32) {
	pal := a.Palette()
	phone := a.isPhoneLayout(c)
	_, _, bottomSafe, _ := c.SafeArea()

	padX := float32(16)
	if !phone {
		padX = 28
	}

	ui.Box(c).Key("space_dashboard_root").Fill().Background(pal.Canvas).Children(func() {
		ui.Column(c).Fill().Children(func() {
			// Top Pull-Down Archive Bar (outside Scroll so dragging down from top always moves the 2-floor deck immediately)
			topBar := func() {
				a.renderDashboardHeader(c, pal, padX, pullDist, pullThreshold)
			}
			if phone {
				topBar()
			} else {
				ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Box(c).FillWidth().MaxWidth(760).Children(topBar)
				})
			}

			sc := ui.Scroll(c).Key("space_dashboard").TrackScroll(&a.DashboardScroll).Grow(1).FillWidth().Background(pal.Canvas).
				HandleInput(func(ev ui.InputEvent) bool {
					return a.handleSpaceBoundaryScroll(ev, SpaceArchive, a.DashboardScroll.Y <= 1)
				})

			sc.Children(func() {
				inner := func() {
					ui.Column(c).FillWidth().Padding(4, padX, 112+bottomSafe, padX).Gap(14).Children(func() {
						a.renderDashboardGreeting(c, pal)
						a.renderDashboardSynthesisCard(c, pal)
						a.renderDashboardWordCloudGlobe(c, pal)
						a.renderDashboardQuestionsCard(c, pal)
					})
				}

				if phone {
					inner()
					return
				}
				ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Box(c).FillWidth().MaxWidth(760).Children(inner)
				})
			})
		})
	})
}

func (a *App) renderDashboardHeader(c *ui.Context, pal SurfacePalette, padX, pullDist, pullThreshold float32) {
	progress := float32(0)
	if pullThreshold > 0 {
		progress = min(float32(1), max(float32(0), pullDist/pullThreshold))
	}
	ready := pullDist >= pullThreshold && pullThreshold > 0

	grabberCol := pal.InkMuted.Alpha(0.45 * progress)
	if ready {
		grabberCol = ColorVermilion.Alpha(0.80)
	}

	headerCol := ui.Column(c).Key("dash_top_pull_header").FillWidth().Padding(10, padX, 6, padX).Gap(5)
	if pullDist > 0.5 {
		headerCol.BorderWidth(1, 0, 0, 0).BorderColor(pal.Border.Alpha(0.6))
	}
	headerCol.Children(func() {
		// Only surface the pull-down damping bar once the user actively drags downward,
		// so at rest the Dashboard doesn't look like a half-open bottom sheet.
		if pullDist > 2.0 {
			ui.Box(c).Width(32 + 14*progress).Height(3.5).Radius(2).
				Background(grabberCol).AlignSelf(ui.Center)
		}

		ui.Box(c).FillWidth().Height(32).Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				a.renderDashboardPortalCue(c, pal, pullDist, pullThreshold)
			})
			if a.BusyTask != "" {
				ui.Box(c).Absolute().Right(0).Top(9).Size(14, 14).PassThrough().Children(func() {
					ui.Spinner(c).Size(14, 14)
				})
			}
		})
	})
}

// renderDashboardGreeting opens the dashboard like the first page of a
// notebook: a greeting, today's date with how much is saved, and one line of
// what the user has been circling around lately.
func (a *App) renderDashboardGreeting(c *ui.Context, pal SurfacePalette) {
	digest := a.DashboardDigest
	now := c.Now()
	if now.IsZero() {
		now = time.Now()
	}

	ui.Column(c).FillWidth().Padding(6, 4, 4, 4).Gap(6).Children(func() {
		ui.Text(c, greetingFor(now)).FontSize(FontGreeting).Bold().TextColor(pal.Ink).SingleLine()

		metric := ui.ButtonBase(c).Key("dash_metric_tile").AlignSelf(ui.Start).
			Radius(RadiusTag).Cursor(ui.CursorPointer).Label("打开思维宫殿")
		mobile.Ink(metric)
		metric.OnClick(func() {
			mygo.Haptics.Selection()
			a.enterArchiveWithTag("")
		}).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%d月%d日 %s", now.Month(), now.Day(), weekdayCN(now))).
					FontSize(FontBody).TextColor(pal.InkSecondary).SingleLine()
				ui.Text(c, "·").FontSize(FontBody).TextColor(pal.InkMuted)
				ui.Text(c, "已存下").FontSize(FontBody).TextColor(pal.InkSecondary).SingleLine()
				ui.Textf(c, "%d", digest.TotalNodes).FontSize(FontBody).Bold().FontFeatures("tnum").
					TextColor(pal.Ink).SingleLine()
				ui.Text(c, "条想法").FontSize(FontBody).TextColor(pal.InkSecondary).SingleLine()
			})
		})

		summary := strings.TrimSpace(digest.PersonaSummary)
		if strings.TrimSpace(a.ShowcaseSpark) != "" {
			summary = strings.TrimSpace(a.ShowcaseSpark)
		}
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Padding(10, 0, 0, 0).Children(func() {
			ui.Box(c).Width(2).FillHeight().Radius(1).Background(ColorVermilion.Alpha(0.7)).Shrink(0)
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, "AI 灵感画像").FontSize(FontCaption).FontWeight(600).LetterSpacing(0.5).
						TextColor(ColorVermilion).SingleLine()
					ui.Spacer(c).Grow(1)
					if a.Deps.AI != nil && a.Deps.AI.Configured() {
						if GhostIconAction(c, "dash_spark_refresh", IconRefresh, "刷新洞察", false).
							Size(22, 22).Clicked() {
							a.RunAsync("正在刷新灵感看板…", func(ctx context.Context) error {
								spark, err := a.Deps.Incubate.SuggestShowcaseSpark(ctx)
								if err != nil {
									return err
								}
								a.Dispatch(func() { a.ShowcaseSpark = spark })
								return nil
							})
						}
					}
				})
				ui.Text(c, digest.PersonaHeadline).FontSize(FontCardTitle).FontWeight(600).
					TextColor(pal.Ink).MaxLines(2)
				if summary != "" {
					ui.Text(c, summary).FontSize(FontMeta + 0.5).LineHeight(1.55).
						TextColor(pal.InkSecondary).MaxLines(2)
				}
			})
		})
	})
}

func greetingFor(t time.Time) string {
	switch h := t.Hour(); {
	case h < 5:
		return "夜深了"
	case h < 11:
		return "早上好"
	case h < 14:
		return "中午好"
	case h < 18:
		return "下午好"
	default:
		return "晚上好"
	}
}

func weekdayCN(t time.Time) string {
	return [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}[t.Weekday()]
}

func dashQuietTextBtn(c *ui.Context, pal SurfacePalette, key, label string, muted bool) ui.Element {
	b := ui.ButtonBase(c).Key(key)
	face := ui.Transparent
	if b.Pressed() {
		face = pal.Border.Alpha(0.45)
	} else if b.Hovered() {
		face = pal.SoftPanel
	}
	fg := pal.InkSecondary
	if muted {
		fg = pal.InkMuted
	}
	if b.Hovered() || b.Pressed() {
		fg = pal.Ink
	}
	b.Padding(4, 7).Radius(RadiusTag).Background(face).
		Cursor(ui.CursorPointer).Shrink(0).Label(label)
	mobile.Ink(b)
	b.Children(func() {
		ui.Text(c, label).FontSize(FontMeta).FontWeight(500).TextColor(fg).SingleLine()
	})
	return b
}

// renderDashboardSynthesisCard surfaces a link the AI noticed between ideas.
// It is only a suggestion: the user can put them under one topic, open them,
// or set the suggestion aside.
func (a *App) renderDashboardSynthesisCard(c *ui.Context, pal SurfacePalette) {
	total := len(a.SleepInsights)
	idx := a.SleepPageIdx
	if idx < 0 {
		idx = 0
	}
	if total > 0 && idx >= total {
		idx = total - 1
	}

	runLbl := "找找联系"
	if total > 0 {
		runLbl = "重新串联"
	}

	StyleSurfaceCard(
		ui.Column(c).Key("dash_synthesis_card").FillWidth().Padding(16, 18).Gap(10),
		pal,
	).Children(func() {
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(1).MinWidth(0).Children(func() {
				SectionEyebrow(c, pal, "灵感串联", true)
				if total > 1 {
					ui.Textf(c, "%d / %d", idx+1, total).
						FontSize(FontMeta).FontFeatures("tnum").TextColor(pal.InkMuted)
				}
			})

			ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Children(func() {
				if total > 1 {
					if GhostIconAction(c, "dash_sleep_prev", IconChevronLeft, "上一条串联", false).
						Size(28, 28).Clicked() {
						mygo.Haptics.Selection()
						a.SleepPageIdx = (idx - 1 + total) % total
					}
					if GhostIconAction(c, "dash_sleep_next", IconChevronRight, "下一条串联", false).
						Size(28, 28).Clicked() {
						mygo.Haptics.Selection()
						a.SleepPageIdx = (idx + 1) % total
					}
				}
				if dashQuietTextBtn(c, pal, "dash_sleep_run", runLbl, false).Clicked() {
					mygo.Haptics.Light()
					a.RunAsync("正在翻看你的灵感，寻找有趣的联系…", func(ctx context.Context) error {
						_, err := a.Deps.Incubate.RunSleepIncubation(ctx)
						if err == nil {
							a.Dispatch(func() { a.SleepPageIdx = 0 })
						}
						return err
					})
				}
			})
		})

		if total == 0 {
			ui.Text(c, "暂无串联线索").FontSize(FontCardTitle).FontWeight(600).TextColor(pal.Ink)
			ui.Text(c, "记得多了，AI 会帮你找出两条想法之间你没注意到的联系。").
				FontSize(FontMeta + 0.5).LineHeight(1.55).TextColor(pal.InkSecondary)
			return
		}

		ins := a.SleepInsights[idx]

		ui.Text(c, ins.Title).FontSize(FontCardTitle + 1).FontWeight(600).LineHeight(1.4).TextColor(pal.Ink)
		ui.Text(c, ins.SparkSummary).FontSize(FontBody).LineHeight(1.62).TextColor(pal.InkSecondary).MaxLines(4)

		var linked []domain.IdeaNode
		for _, nid := range ins.ConnectedNodeIDs {
			if nd, ok := a.NodeByID[nid]; ok {
				linked = append(linked, nd)
				if len(linked) >= 3 {
					break
				}
			}
		}

		if len(linked) > 0 {
			ui.Column(c).FillWidth().Gap(2).Padding(2, 0, 0, 0).Children(func() {
				for _, nd := range linked {
					node := nd
					linkBtn := ui.ButtonBase(c).Key(fmt.Sprintf("dash_sleep_link_%s_%s", ins.ID, node.ID))
					face := ui.Transparent
					if linkBtn.Pressed() {
						face = pal.Border.Alpha(0.45)
					} else if linkBtn.Hovered() {
						face = pal.SoftPanel
					}
					linkBtn.FillWidth().Padding(7, 8).Radius(RadiusControl).Background(face).
						Cursor(ui.CursorPointer).Label("查看关联灵感：" + node.Title)
					mobile.Ink(linkBtn)
					if linkBtn.Clicked() {
						mygo.Haptics.Selection()
						a.openNodeDetail(c, node.ID)
					}
					linkBtn.Children(func() {
						ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, SVGForIconKey(domain.ResolveIdeaIconKey(node))).Size(14, 14).
								TextColor(ColorsForTheme(node.Theme).Mid).Shrink(0)
							ui.Text(c, node.Title).FontSize(FontBody).FontWeight(500).
								TextColor(pal.Ink).SingleLine().Grow(1).MinWidth(0)
							ui.Text(c, domain.ResolveIdeaFolder(node)).FontSize(FontCaption).
								TextColor(pal.InkMuted).SingleLine().Shrink(0)
						})
					})
				}
			})
		}

		ui.Row(c).FillWidth().Justify(ui.End).AlignItems(ui.Center).Gap(8).Children(func() {
			if len(linked) >= 2 && !sameTopic(linked) {
				target := domain.ResolveIdeaFolder(linked[0])
				if PillAction(c, "dash_sleep_merge_"+ins.ID, IconArchiveFolder, "放进同一主题", false).Clicked() {
					mygo.Haptics.Success()
					for _, nd := range linked[1:] {
						if _, err := a.Deps.Organize.MoveToTopic(nd.ID, target); err != nil {
							a.setErrorBanner(err.Error())
							return
						}
					}
					_ = a.Deps.Store.DismissSleepInsight(ins.ID)
					_ = a.ReloadVault()
					a.setBanner("都放进了「" + target + "」")
				}
			}
			if dashQuietTextBtn(c, pal, "dash_sleep_dismiss_"+ins.ID, "知道了", true).Clicked() {
				mygo.Haptics.Light()
				_ = a.Deps.Store.DismissSleepInsight(ins.ID)
				_ = a.ReloadVault()
			}
		})
	})
}

func sameTopic(nodes []domain.IdeaNode) bool {
	for _, n := range nodes[1:] {
		if !domain.SameAxisName(domain.ResolveIdeaFolder(n), domain.ResolveIdeaFolder(nodes[0])) {
			return false
		}
	}
	return true
}

// renderDashboardQuestionsCard lists the open questions the AI left on recent
// ideas, numbered like the ones inside an idea so the two read as one thing.
func (a *App) renderDashboardQuestionsCard(c *ui.Context, pal SurfacePalette) {
	type questionItem struct {
		NodeID   string
		Question string
	}
	var items []questionItem
	for _, n := range a.Nodes {
		if len(n.GuidingQuestions) == 0 {
			continue
		}
		q := strings.TrimSpace(n.GuidingQuestions[0])
		if q == "" {
			continue
		}
		items = append(items, questionItem{NodeID: n.ID, Question: q})
		if len(items) >= 3 {
			break
		}
	}

	StyleSurfaceCard(
		ui.Column(c).Key("dash_questions_card").FillWidth().Padding(16, 18).Gap(4),
		pal,
	).Children(func() {
		ui.Box(c).FillWidth().Padding(0, 0, 6, 0).Children(func() {
			SectionEyebrow(c, pal, "待深化追问", false)
		})

		if len(items) == 0 {
			ui.Text(c, "暂无待深化线索").FontSize(FontMeta).TextColor(pal.InkSecondary).Padding(4, 0)
			return
		}

		for i, item := range items {
			it := item
			if i > 0 {
				ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.6))
			}
			rowBtn := ui.ButtonBase(c).Key(fmt.Sprintf("dash_q_%s", it.NodeID))
			face := ui.Transparent
			if rowBtn.Pressed() {
				face = pal.Border.Alpha(0.4)
			} else if rowBtn.Hovered() {
				face = pal.SoftPanel
			}
			rowBtn.FillWidth().Padding(11, 2).Radius(RadiusControl).
				Background(face).Cursor(ui.CursorPointer).Label(it.Question)
			mobile.Ink(rowBtn)
			if rowBtn.Clicked() {
				mygo.Haptics.Selection()
				a.openNodeDetail(c, it.NodeID)
			}
			rowBtn.Children(func() {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
					ui.Textf(c, "%02d", i+1).FontSize(FontMeta).FontWeight(700).FontFeatures("tnum").
						TextColor(ColorVermilion).Padding(2, 0, 0, 0).Shrink(0)
					ui.Text(c, it.Question).FontSize(FontBody).LineHeight(1.55).TextColor(pal.Ink).
						Grow(1).MinWidth(0).MaxLines(2)
					ui.Icon(c, IconChevronRight).Size(14, 14).TextColor(pal.InkMuted).Shrink(0).Margin(3, 0, 0, 0)
				})
			})
		}
	})
}

func trimText(s string, maxRunes int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxRunes {
		return string(r)
	}
	return string(r[:maxRunes]) + "…"
}
