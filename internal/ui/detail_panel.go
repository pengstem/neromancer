package ui

import (
	"context"
	"fmt"
	"hash/fnv"
	"math"
	"os"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/service"
)

func (a *App) renderDetailSheet(c *ui.Context) {
	if !a.isPhoneLayout(c) {
		a.DetailSheetOpen = false
		return
	}
	// Defer mounting the underlying DetailSheet while a child sheet (Raw Evidence or Share)
	// is open so two sheet grabbers and close buttons never stack on top of each other.
	if a.EvidenceModalOpen || a.ShareModalOpen {
		return
	}
	pal := a.Palette()
	sheetBg := pal.Card
	mobile.Sheet(c, &a.DetailSheetOpen, mobile.SheetOptions{
		Detents:    []float32{0.82, 0.95},
		Background: &sheetBg,
		Label:      "灵感详情",
	}, func() {
		ui.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
			ui.Box(c).FillWidth().Padding(14, 18, 0, 18).Children(func() {
				RenderSheetHeader(c, pal, SheetHeaderProps{
					Icon:     IconBulb,
					Title:    "灵感详情",
					CloseKey: "detail_close",
					OnClose: func() {
						a.DetailSheetOpen = false
					},
				})
			})
			a.renderDetailContent(c)
		})
	})
}

func (a *App) renderDetailContent(c *ui.Context) {
	pal := a.Palette()

	node, ok := a.SelectedNode()
	if !ok {
		ui.Column(c).Fill().Center().Padding(28, 28, 48, 28).Gap(10).Children(func() {
			ui.Icon(c, IconBulb).Size(24, 24).TextColor(ColorVermilion)
			ui.Text(c, "点选一条灵感查看详情").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
		})
		return
	}

	orbPal := ColorsForTheme(node.Theme)
	evCount := len(a.SelectedEvidences)

	ui.Scroll(c).TrackScroll(&a.DetailScroll).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).FillWidth().Padding(14, 18, 88, 18).Gap(20).Children(func() {
			// Title, then where it lives and when.
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Start).Children(func() {
					ui.Box(c).Padding(4, 0, 0, 0).Shrink(0).Children(func() {
						ui.Icon(c, SVGForIconKey(domain.ResolveIdeaIconKey(node))).Size(20, 20).TextColor(orbPal.Mid)
					})
					ui.Text(c, node.Title).FontSize(FontHero).Bold().LineHeight(1.3).
						TextColor(pal.Ink).Grow(1).MinWidth(0).MaxLines(3)
					if GhostIconAction(c, "detail_share", IconShare, "分享", false).Clicked() {
						mygo.Haptics.Selection()
						a.ShareNodeID = node.ID
						a.ShareModalOpen = true
					}
				})
				ui.Row(c).Padding(0, 0, 0, 30).Gap(8).AlignItems(ui.Center).Children(func() {
					topicBtn := ui.ButtonBase(c).Key("detail_topic").
						Padding(4, 10, 4, 8).Radius(RadiusPill).Gap(6).AlignItems(ui.Center).
						Background(pal.SoftPanel).Cursor(ui.CursorPointer).Label("换个主题")
					mobile.Ink(topicBtn)
					topicBtn.OnClick(func() {
						mygo.Haptics.Selection()
						a.TopicPickerOpen = true
					}).Children(func() {
						ui.Box(c).Size(6, 6).Radius(3).Background(orbPal.Mid).Shrink(0)
						ui.Text(c, domain.ResolveIdeaFolder(node)).FontSize(FontMeta).FontWeight(600).
							TextColor(pal.InkSecondary).SingleLine()
						ui.Icon(c, IconChevronDown).Size(11, 11).TextColor(pal.InkMuted)
					})
					ui.Text(c, formatChineseShortDate(node.UpdatedAt)).
						FontSize(FontMeta).FontFeatures("tnum").TextColor(pal.InkMuted)
				})
			})

			a.renderDetailOriginalWords(c, pal, node, evCount)

			// What the AI made of it, clearly marked as the AI's.
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				SectionEyebrow(c, pal, "AI 整理", false)
				ui.Text(c, node.ConversationalSummary).
					FontSize(FontBody + 1).LineHeight(1.72).TextColor(pal.Ink)
				if len(node.Tags) > 0 {
					ui.Row(c).FillWidth().Wrap().Gap(6).AlignItems(ui.Center).Padding(2, 0, 0, 0).Children(func() {
						for i, rawTag := range node.Tags {
							t := cleanTagLabel(rawTag)
							if t == "" {
								continue
							}
							chip := ui.ButtonBase(c).Key(fmt.Sprintf("dtag_%d_%s", i, t)).
								Radius(RadiusTag).Cursor(ui.CursorPointer).Label(t)
							mobile.Ink(chip)
							chip.OnClick(func() {
								mygo.Haptics.Selection()
								a.filterByTagFromDetail(t)
							}).Children(func() {
								QuietTagChip(c, pal, t)
							})
						}
					})
				}
			})

			a.renderGuidingQuestionsSection(c, pal, ColorVermilion, node)
			a.renderActionPlanSection(c, pal, node)
			a.renderDetailDrawRow(c, pal, node)
		})
	})
}

// renderDetailOriginalWords puts the user's own words first: the latest raw
// capture as it was said, written or shot, with a way into all of them.
func (a *App) renderDetailOriginalWords(c *ui.Context, pal SurfacePalette, node domain.IdeaNode, evCount int) {
	var ev domain.RawEvidence
	for _, e := range a.SelectedEvidences {
		if ev.ID == "" || e.CapturedAt.After(ev.CapturedAt) {
			ev = e
		}
	}
	ui.Column(c).FillWidth().Padding(16, 18).Gap(12).Radius(RadiusCard).
		Background(pal.SoftPanel).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			SectionEyebrow(c, pal, "原话", true).Grow(1)
			if ev.ID != "" {
				ui.Text(c, ev.CapturedAt.Format("1月2日 15:04")).FontSize(FontCaption).
					FontFeatures("tnum").TextColor(pal.InkMuted).SingleLine()
			}
		})

		if ev.ID == "" {
			ui.Text(c, "这条还没有原始记录").FontSize(FontBody).TextColor(pal.InkSecondary)
			return
		}
		if txt := strings.TrimSpace(ev.RawText); txt != "" {
			ui.Text(c, "“"+txt+"”").FontSize(FontCardTitle).LineHeight(1.72).TextColor(pal.Ink).MaxLines(8)
		}
		if ev.ImagePath != "" {
			if src := a.loadCachedImage(ev.ImagePath); src != nil {
				ui.Image(c, src).FillWidth().Height(180).Radius(RadiusControl).Fit(ui.Cover)
			}
		}

		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			if ev.AudioPath != "" && a.Deps.Media != nil {
				playing := a.Deps.Media.IsPlayingPath(ev.AudioPath)
				lbl, ic := "听原声", IconPlay
				if playing {
					lbl, ic = "停止播放", IconStop
				}
				if PillAction(c, "detail_play_"+ev.ID, ic, lbl, false).Clicked() {
					if playing {
						a.dismissBanner()
					} else if err := a.Deps.Media.PlayAudio(ev.AudioPath); err != nil {
						a.setErrorBanner(err.Error())
					} else {
						a.setBanner(playbackBannerText)
					}
				}
				if ev.DurationMs > 0 {
					ui.Text(c, formatClipDuration(ev.DurationMs)).FontSize(FontMeta).
						FontFeatures("tnum").TextColor(pal.InkMuted)
				}
			}
			ui.Spacer(c).Grow(1)
			evBtn := ui.ButtonBase(c).Key("detail_raw_ev").
				Padding(6, 10).Radius(RadiusPill).Gap(4).AlignItems(ui.Center).Shrink(0).
				Cursor(ui.CursorPointer).Label("原始记录")
			mobile.Ink(evBtn)
			evBtn.OnClick(func() {
				mygo.Haptics.Selection()
				a.FocusEvidenceID = ""
				a.EvidenceModalOpen = true
			}).Children(func() {
				ui.Textf(c, "全部 %d 段原话", evCount).FontSize(FontMeta).FontWeight(600).
					TextColor(pal.InkSecondary).SingleLine()
				ui.Icon(c, IconChevronRight).Size(12, 12).TextColor(pal.InkMuted)
			})
		})
	})
}

// renderDetailDrawRow is the quiet way into the workbench: draw this idea out
// as a picture or a step-by-step explanation, starting from its title.
func (a *App) renderDetailDrawRow(c *ui.Context, pal SurfacePalette, node domain.IdeaNode) {
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.7))
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, "画出来看看").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
				ui.Text(c, "把这条想法画成一张图，或者拆成一步步的讲解").
					FontSize(FontMeta).TextColor(pal.InkMuted).MaxLines(2)
			})
			if PillAction(c, "detail_draw", IconBench, "去画", false).Shrink(0).Clicked() {
				mygo.Haptics.Selection()
				a.openWorkbenchFor(node)
			}
		})
	})
}

func (a *App) renderGuidingQuestionsSection(c *ui.Context, pal SurfacePalette, accentNumCol ui.Color, node domain.IdeaNode) {
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "再想一步").FontSize(FontCardTitle).Bold().TextColor(pal.Ink).Grow(1)
			if GhostTextAction(c, "detail_refresh_q", IconRefresh, "换个角度").Shrink(0).Clicked() {
				nodeID := node.ID
				a.RunAsync("正在想几个新角度…", func(ctx context.Context) error {
					_, err := a.Deps.Incubate.RefreshGuidingQuestions(ctx, nodeID)
					return err
				})
			}
		})

		if len(node.GuidingQuestions) == 0 {
			ui.Text(c, "暂无追问").
				FontSize(FontBody).LineHeight(1.5).TextColor(pal.InkSecondary).Padding(4, 0)
			return
		}

		for i, q := range node.GuidingQuestions {
			if i > 0 {
				ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.55))
			}
			ui.Row(c).Key(fmt.Sprintf("gq_%d", i)).FillWidth().
				Padding(9, 2).Gap(10).AlignItems(ui.Start).
				Children(func() {
					ui.Textf(c, "%02d", i+1).FontSize(FontCaption).FontWeight(700).
						FontFeatures("tnum").TextColor(accentNumCol).Padding(2, 0, 0, 0).Shrink(0)
					ui.Text(c, q).FontSize(FontBody).LineHeight(1.56).TextColor(pal.Ink).Grow(1).MinWidth(0)
				})
		}
	})
}

func (a *App) renderActionPlanSection(c *ui.Context, pal SurfacePalette, node domain.IdeaNode) {
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.7))

		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Grow(1).MinWidth(0).Gap(7).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, IconSpark).Size(16, 16).TextColor(pal.Accent)
				ui.Text(c, "行动方案").FontSize(FontCardTitle).Bold().TextColor(pal.Ink)
			})
			if PillAction(c, "detail_ai_plan", IconSpark, "AI 帮忙", true).Shrink(0).Clicked() {
				nodeID := node.ID
				a.RunAsync("正在帮你整理行动步骤…", func(ctx context.Context) error {
					_, err := a.Deps.Incubate.GenerateActionPlan(ctx, nodeID)
					return err
				})
			}
		})

		if strings.TrimSpace(node.ActionPlanMD) != "" {
			ui.Box(c).FillWidth().Padding(14, 16).Radius(RadiusCard).
				Background(pal.SoftPanel).Border(1, pal.Border.Alpha(0.65)).
				Children(func() {
					markdown.View(c, node.ActionPlanMD, &a.MarkdownOpts).FillWidth()
				})
		}
	})
}

func (a *App) renderEvidenceModal(c *ui.Context) {
	pal := a.Palette()
	node, ok := a.SelectedNode()
	if !ok {
		a.EvidenceModalOpen = false
	}

	sheetBg := pal.Card
	mobile.Sheet(c, &a.EvidenceModalOpen, mobile.SheetOptions{
		Detents:    []float32{0.94, 0.78},
		Background: &sheetBg,
		Label:      "原始记录",
	}, func() {
		if !ok {
			return
		}
		ui.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Padding(14, 18, 16, 18).Gap(10).Children(func() {
			RenderSheetHeader(c, pal, SheetHeaderProps{
				Icon:     IconArchive,
				Title:    "原始记录",
				Subtitle: node.Title,
				CloseKey: "ev_close",
				OnClose: func() {
					a.EvidenceModalOpen = false
					a.FocusEvidenceID = ""
				},
			})

			ui.Scroll(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
				ui.Column(c).FillWidth().Gap(4).Padding(2, 0, 8, 0).Children(func() {
					evidences := a.SelectedEvidences
					if a.FocusEvidenceID != "" {
						var one []domain.RawEvidence
						for _, ev := range evidences {
							if ev.ID == a.FocusEvidenceID {
								one = append(one, ev)
							}
						}
						evidences = one
					}
					for i, ev := range evidences {
						item := ev
						modIcon, modLabel := detailModalityMeta(item.Modality)
						if i > 0 {
							ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.65))
						}

						ui.Column(c).Key("ev_item_"+item.ID).FillWidth().
							Padding(12, 2).Gap(9).
							Children(func() {
								ui.Row(c).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
									ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
										ui.Icon(c, modIcon).Size(13, 13).TextColor(pal.Accent)
										ui.Textf(c, "%02d · %s", i+1, modLabel).
											FontSize(FontCaption).FontWeight(700).FontFeatures("tnum").TextColor(pal.Accent)
									})

									ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
										ui.Icon(c, IconClock).Size(12, 12).TextColor(pal.InkMuted)
										ui.Text(c, item.CapturedAt.Format("2006-01-02 15:04")).
											FontSize(FontCaption).FontFeatures("tnum").TextColor(pal.InkMuted)
									})

									ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
										ui.Icon(c, IconMapPin).Size(12, 12).TextColor(pal.InkMuted)
										ui.Text(c, item.Scene.LocationSummaryLine()).
											FontSize(FontCaption).TextColor(pal.InkSecondary)
									})
								})

								if strings.TrimSpace(item.RawText) != "" {
									ui.Row(c).FillWidth().Gap(10).Padding(2, 0).AlignItems(ui.Stretch).
										Children(func() {
											ui.Box(c).Width(2.5).Radius(2).Background(pal.Accent.Alpha(0.55)).Shrink(0)
											ui.Text(c, item.RawText).FontSize(FontBody).LineHeight(1.56).
												TextColor(pal.Ink).Grow(1).MinWidth(0)
										})
								}

								if item.Modality == "voice" || item.AudioPath != "" {
									ui.Row(c).FillWidth().Gap(10).Padding(8, 10).Radius(RadiusControl).
										Background(pal.SoftPanel).Border(1, pal.Border.Alpha(0.65)).AlignItems(ui.Center).
										Children(func() {
											playing := a.Deps.Media != nil && a.Deps.Media.IsPlayingPath(item.AudioPath)
											playLabel := "播放原声"
											playIcon := IconPlay
											if playing {
												playLabel = "停止播放"
												playIcon = IconStop
											}
											if PillAction(c, "play_"+item.ID, playIcon, playLabel, false).Shrink(0).Clicked() {
												if playing {
													a.dismissBanner()
												} else if err := a.Deps.Media.PlayAudio(item.AudioPath); err != nil {
													a.setErrorBanner(err.Error())
												} else {
													a.setBanner(playbackBannerText)
												}
											}

											evID := item.ID
											barCol := pal.Accent.Alpha(0.78)
											ui.Box(c).Grow(1).Height(26).MinWidth(60).Draw(func(p *ui.Painter, r ui.Rect) {
												drawEvidenceWaveform(p, r, evID, barCol)
											})

											if item.DurationMs > 0 {
												ui.Textf(c, "%.1fs", float64(item.DurationMs)/1000.0).
													FontSize(FontCaption).FontWeight(500).TextColor(pal.InkMuted).Shrink(0)
											}
										})
								}

								if item.ImagePath != "" {
									if src := a.loadCachedImage(item.ImagePath); src != nil {
										ui.Column(c).Padding(8, 8, 12, 8).Radius(RadiusControl).
											Background(pal.Card).Border(1, pal.Border).
											Shadow(0, 2, 8, 0, ui.RGBA(0, 0, 0, 0.05)).
											Children(func() {
												ui.Image(c, src).Size(156, 112).Radius(RadiusTag).Fit(ui.Contain)
											})
									}
								}
							})
					}
				})
			})

			ui.Box(c).FillWidth().Height(1).Background(pal.Border.Alpha(0.75))

			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.TextInput(c, &a.AppendEvidenceText).
					Placeholder("再补一句当时的想法…").
					Background(pal.SoftPanel).
					Grow(1)
				if PillAction(c, "ev_append", IconPlus, "补充", true).Shrink(0).Clicked() && strings.TrimSpace(a.AppendEvidenceText) != "" {
					text := a.AppendEvidenceText
					a.AppendEvidenceText = ""
					_, err := a.Deps.Capture.CaptureQuick(context.Background(), service.QuickCaptureInput{
						RawText:      text,
						Modality:     "text",
						TargetNodeID: node.ID,
					})
					if err != nil {
						a.setErrorBanner(err.Error())
					} else {
						mygo.Haptics.Success()
						_ = a.ReloadVault()
						a.setBanner("已补上一条新记录")
					}
				}
			})
		})
	})
}

func detailModalityMeta(modality string) (*ui.SVG, string) {
	switch modality {
	case "voice":
		return IconMic, "语音"
	case "image":
		return IconImage, "图片"
	case "sketch":
		return IconSpark, "涂鸦"
	default:
		return IconQuill, "文字"
	}
}

func drawEvidenceWaveform(p *ui.Painter, r ui.Rect, seedID string, col ui.Color) {
	const bars = 24
	if r.W < 24 || r.H < 8 {
		return
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(seedID))
	seed := h.Sum32()

	step := r.W / float32(bars)
	barW := max(float32(2.0), min(float32(3.5), step*0.56))
	cy := r.Y + r.H/2

	for i := 0; i < bars; i++ {
		// Deterministic pseudo-random wave with natural speech cadence envelope
		seed = seed*1664525 + 1013904223
		rand01 := float64(seed&0xFFFF) / 65535.0
		t := float64(i) / float64(bars-1)
		env := 0.55 + 0.45*math.Sin(t*math.Pi)
		wave := 0.25 + 0.70*rand01*env
		barH := max(float32(4.0), r.H*float32(wave))
		x := r.X + float32(i)*step + (step-barW)/2
		p.Fill(ui.Rect{X: x, Y: cy - barH/2, W: barW, H: barH}, col, barW/2)
	}
}

func (a *App) loadCachedImage(path string) ui.ImageSource {
	if src, ok := a.imgCache[path]; ok {
		return src
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	src, err := ui.DecodeImage(raw)
	if err != nil {
		return nil
	}
	a.imgCache[path] = src
	return src
}

// renderTopicPicker lets the user move the selected idea to another topic, or
// start a new one. The AI files ideas on its own; this is how the user
// overrules it.
func (a *App) renderTopicPicker(c *ui.Context) {
	node, ok := a.SelectedNode()
	if !ok {
		a.TopicPickerOpen = false
		a.TopicDraftOpen = false
		return
	}
	current := domain.ResolveIdeaFolder(node)
	move := func(name string) {
		if _, err := a.Deps.Organize.MoveToTopic(node.ID, name); err != nil {
			a.setErrorBanner(err.Error())
			return
		}
		mygo.Haptics.Success()
		_ = a.ReloadVault()
		a.SelectNode(node.ID)
		a.setBanner("已放进「" + strings.TrimSpace(name) + "」")
	}

	var actions []mobile.Action
	for _, tp := range a.Topics {
		name := tp.Name
		label := name
		if domain.SameAxisName(name, current) {
			label = name + "（现在在这里）"
		}
		actions = append(actions, mobile.Action{
			Label:    label,
			Disabled: domain.SameAxisName(name, current),
			OnTap:    func() { move(name) },
		})
	}
	actions = append(actions, mobile.Action{
		Label: "新建一个主题…",
		OnTap: func() {
			a.TopicDraft = ""
			a.TopicDraftOpen = true
		},
	})
	mobile.ActionSheet(c, &a.TopicPickerOpen, mobile.ActionSheetOptions{
		Title:  "放进哪个主题",
		Cancel: "取消",
	}, actions...)

	pal := a.Palette()
	sheetBg := pal.Card
	mobile.Sheet(c, &a.TopicDraftOpen, mobile.SheetOptions{
		Detents:    []float32{0.36},
		Background: &sheetBg,
		Label:      "新建主题",
	}, func() {
		ui.Column(c).FillWidth().Padding(14, 18, 18, 18).Gap(14).Children(func() {
			RenderSheetHeader(c, pal, SheetHeaderProps{
				Title:    "新建主题",
				Subtitle: "起个你一眼能认出来的名字",
				CloseKey: "topic_draft_close",
				OnClose:  func() { a.TopicDraftOpen = false },
			})
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				field := ui.TextInput(c, &a.TopicDraft).
					Placeholder("比如：阳台上的花").
					Label("主题名").
					Background(pal.SoftPanel).
					Grow(1).MinWidth(0)
				submit := func() {
					if strings.TrimSpace(a.TopicDraft) == "" {
						return
					}
					a.TopicDraftOpen = false
					move(a.TopicDraft)
				}
				if field.Submitted() {
					submit()
				}
				if PillAction(c, "topic_draft_ok", IconCheck, "放进去", true).Clicked() {
					submit()
				}
			})
		})
	})
}
