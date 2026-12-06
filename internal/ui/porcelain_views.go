package ui

import (
	"fmt"
	"math"
	"strings"
	"syncmaid/internal/appcore"
	"syncmaid/internal/filefilter"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type uiScreen uint8

const (
	screenTasks uiScreen = iota
	screenTopology
	screenHistory
	screenSettings
	screenImport
	screenRegex
	screenMirrorConfirm
)

func (a *application) activeScreen() uiScreen {
	switch {
	case a.manual.mirrorPreview != nil:
		return screenMirrorConfirm
	case a.regexSession != nil:
		return screenRegex
	case a.importPreview != nil:
		return screenImport
	case a.settingsOpen:
		return screenSettings
	case a.topologyOpen:
		return screenTopology
	case a.historyOpen:
		return screenHistory
	default:
		return screenTasks
	}
}

func (a *application) manualView(c *ui.Context) {
	c.SetTheme(&porcelain)
	e2eConfigureView(c)
	width, height := c.Size()
	screen := a.activeScreen()
	modalLocked := screen == screenMirrorConfirm || screen == screenImport || screen == screenRegex

	ui.Row(c).Fill().Gap(0).Children(func() {
		// Level 1: Pitch-Black Numeric Spine (84px) with centered 01-04 routes & bottom barcode
		ui.Column(c).Width(84).FillHeight().Background(marathonBlack).BorderWidth(0, 1, 0, 0).BorderColor(marathonBlackLine).AlignItems(ui.Center).Gap(0).Children(func() {
			railDisabled := modalLocked || a.cards.editor || a.configBusy()
			spineBtn := func(target uiScreen, num, label string, click func()) {
				active := screen == target
				btn := ui.ButtonBase(c).Label(a.tr(label)).FillWidth().Height(66).Padding(4, 0).Disabled(railDisabled)
				bg := ui.Transparent
				numFg := marathonWhite
				labelFg := marathonDarkMuted
				if active {
					bg = marathonAccent
					numFg = marathonBlack
					labelFg = marathonBlack
				} else if btn.Hovered() {
					bg = marathonDarkHover
					numFg = marathonWhite
					labelFg = marathonWhite
					btn = btn.Border(2, marathonAccent)
				}
				btn.Background(bg).TextColor(numFg).Children(func() {
					ui.Column(c).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(2).Children(func() {
						ui.Text(c, num).Font("Consolas").FontSize(22).FontWeight(700).TextColor(numFg).SingleLine()
						ui.Text(c, a.tr(label)).FontSize(12).FontWeight(700).TextColor(labelFg).SingleLine()
					})
				}).OnClick(click)
			}
			ui.Box(c).Grow(1)
			ui.Column(c).FillWidth().Gap(6).Children(func() {
				spineBtn(screenTasks, "01", "任务", func() { a.settingsOpen = false; a.topologyOpen = false; a.historyOpen = false })
				spineBtn(screenTopology, "02", "拓扑", func() { a.topologyOpen = true; a.settingsOpen = false; a.historyOpen = false })
				spineBtn(screenHistory, "03", "历史", a.openHistoryScreen)
				spineBtn(screenSettings, "04", "设置", func() { a.settingsOpen = !a.settingsOpen; a.historyOpen = false; a.topologyOpen = false })
			})
			ui.Box(c).Grow(1)
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(0, 0, 14, 0).Gap(5).Children(func() {
				ui.Box(c).Size(55, 18).Draw(func(p *ui.Painter, r ui.Rect) {
					bars := []struct {
						x, w  float32
						color ui.Color
					}{
						{0, 6, marathonWhite},
						{10, 3, marathonWhite},
						{17, 11, marathonAccent},
						{32, 3, marathonWhite},
						{39, 8, marathonWhite},
						{51, 4, marathonDarkMuted},
					}
					for _, b := range bars {
						p.Fill(ui.Rect{X: r.X + b.x, Y: r.Y, W: b.w, H: r.H}, b.color, 0)
					}
				})
				ui.Text(c, "SYNCMAID").Font("Consolas").FontSize(10).FontWeight(700).TextColor(marathonWhite).SingleLine()
			})
		})

		// Main Stage
		ui.Column(c).Grow(1).FillHeight().Background(marathonWhite).Gap(0).Children(func() {
			if a.isRunning() || a.liveSnapshot.Active {
				a.globalExecutionBanner(c, width)
			}
			switch screen {
			case screenMirrorConfirm:
				a.mirrorPreviewView(c)
				return
			case screenRegex:
				a.regexMigrationView(c)
				return
			case screenImport:
				a.importView(c)
				return
			case screenSettings:
				ui.Column(c).Fill().Children(func() { a.settingsView(c) })
				return
			case screenTopology:
				a.topologyView(c)
				return
			case screenHistory:
				a.historyViewContent(c)
				return
			}
			a.tasksMasterDetailView(c, width)
		})
	})

	if a.cards.editor && !a.cards.destinations && screen == screenTasks {
		sheetWidth := min(float32(520), width-48)
		sheetHeight := min(float32(560), height-48)
		ui.Overlay(c, func() {
			back := ui.Box(c).Absolute().Left(0).Top(0).Size(width, height).Background(ui.Color{R: 6, G: 7, B: 8, A: 140}).Modal()
			if back.OverlayShortcut(0, ui.KeyEscape) {
				a.closeTaskEditor()
			}
			ui.Column(c).Absolute().Left((width-sheetWidth)/2).Top((height-sheetHeight)/2).Width(sheetWidth).Height(sheetHeight).LineHeight(1.25).Background(marathonWhite).Border(2, marathonBlack).Gap(0).Padding(0).Children(func() {
				a.taskEditorView(c, sheetWidth)
			})
		})
	}
}

func (a *application) tasksMasterDetailView(c *ui.Context, width float32) {
	listW := float32(244)
	if width < 860 {
		listW = 204
	}

	selectedID := a.manual.id
	if selectedID == "" && a.tasks != nil && len(a.tasks.Tasks) > 0 {
		selectedID = a.tasks.Tasks[0].ID
	}

	ui.Row(c).Grow(1).FillWidth().Gap(0).Children(func() {
		// Level 2 Left: Flat Task List Column (top padding 16px matches right Hero NotchCard)
		ui.Column(c).Width(listW).FillHeight().Background(marathonWhite).Gap(0).Children(func() {
			ui.Column(c).FillWidth().Padding(16, 12, 12, 12).Gap(8).Children(func() {
				ribbonInkButton(c, "+ "+a.tr("新建任务")).FillWidth().Height(34).Disabled(!a.canCreateTask()).OnClick(func() {
					a.newManual()
					a.cards.editor = true
					a.cards.destinations = false
				})
				ui.Row(c).FillWidth().Gap(6).Children(func() {
					porcelainButton(c, a.tr("全部运行")).Grow(1).Padding(4, 6).FontSize(12).Disabled(!a.canStartRun()).Tooltip(a.tr("按已保存顺序串行运行；停止会丢弃余下任务。")).OnClick(a.startBatch)
					if a.watchPhase == watchesPaused {
						porcelainButton(c, a.tr("恢复自动")).Grow(1).Padding(4, 6).FontSize(12).Disabled(!a.canStartRun()).OnClick(a.resumeWatches)
					} else {
						porcelainButton(c, a.tr("暂停自动")).Grow(1).Padding(4, 6).FontSize(12).Disabled(a.watchPhase != watchesServing).OnClick(func() { a.stopWatches(watchesPaused) })
					}
				})
			})
			ui.Box(c).Height(1).FillWidth().Background(marathonHairline)
			porcelainScroll(c, &a.scrolls.taskList, func() {
				ui.Column(c).FillWidth().Gap(0).Children(func() {
					if a.tasks == nil {
						return
					}
					for _, t := range a.tasks.Tasks {
						id := t.ID
						active := id == selectedID
						row := ui.ButtonBase(c).Label(t.Name).Tooltip(t.Name).Justify(ui.Start).FillWidth().Padding(11, 12).BorderWidth(0, 0, 1, 0).BorderColor(marathonHairline)
						if active {
							row = paintRibbonStripe(row.Background(marathonAccentTint))
						} else if row.Hovered() {
							row = row.Background(marathonSoft)
						} else {
							row = row.Background(marathonWhite)
						}
						_, health := a.taskHealth(t)
						kindTag := "SYNC"
						kindColor := ribbonBlue
						if t.Kind == taskconfig.Moving {
							kindTag = "MOVE"
							kindColor = ribbonMove
						}
						triggerLabel := a.taskTriggerText(t)
						row.Children(func() {
							ui.Column(c).FillWidth().Gap(4).Children(func() {
								ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
									name := ui.Text(c, t.Name).FontSize(14).SingleLine().Grow(1).Shrink(1).MinWidth(0).Ellipsis("…")
									if active {
										name.FontWeight(700)
									} else {
										name.FontWeight(600)
									}
									marathonBadge(c, kindTag, kindColor, marathonWhite)
								})
								porcelainPath(c, t.SourcePath)
								ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
									ui.Box(c).Size(6, 6).Background(health)
									ui.Text(c, triggerLabel).FontSize(12).TextColor(porcelain.TextMuted).Grow(1).SingleLine().Ellipsis("…")
									ui.Text(c, fmt.Sprintf("%d %s", len(t.Destinations), a.tr("目标"))).FontSize(12).TextColor(porcelain.TextMuted)
								})
							})
						}).Disabled(!a.canSwitchTask()).OnClick(func() {
							a.selectManual(id)
						})
					}
				})
			}).Grow(1).FillWidth()
		})
		ui.Box(c).Width(1).FillHeight().Background(porcelain.Border)

		// Level 2 Right: Selected Task Detail + Collapsible Source Preview
		ui.Column(c).Grow(1).FillHeight().Background(marathonWhite).Gap(0).Children(func() {
			a.taskStatusBanners(c)
			if a.tasks == nil || len(a.tasks.Tasks) == 0 {
				ui.Column(c).Grow(1).FillWidth().AlignItems(ui.Center).Justify(ui.Center).Gap(10).Padding(24).Children(func() {
					if maidAvatar != nil {
						ui.Image(c, maidAvatar).Size(48, 48)
					}
					ui.Text(c, a.tr("暂无同步任务")).FontSize(15).TextColor(porcelain.TextMuted)
					ribbonInkButton(c, "+ "+a.tr("新建任务")).Disabled(!a.canCreateTask()).OnClick(func() {
						a.newManual()
						a.cards.editor = true
						a.cards.destinations = false
					})
				})
				return
			}
			task, err := a.tasks.Find(selectedID)
			if err != nil {
				task = a.tasks.Tasks[0]
			}
			a.selectedTaskDetailView(c, task, width)
		})
	})
}

func (a *application) taskStatusBanners(c *ui.Context) {
	if a.taskError != nil {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(8, 16).Background(ribbonWarnSoft).BorderWidth(0, 0, 1, 0).BorderColor(porcelain.Border).Children(func() {
			ui.Text(c, a.tr("任务文件不可用，已阻止保存与运行: ")+a.taskError.Error()).FontSize(13).TextColor(porcelain.Danger).Grow(1)
			if backup, ok := a.taskRecovery(); ok {
				porcelainButton(c, a.tr("恢复任务备份")).Disabled(!a.taskRecoveryAllowed()).OnClick(func() { a.confirmTaskRecovery(backup) })
			}
		})
	}
	if a.recoveryNotice.Key != "" {
		ui.Text(c, a.render(a.recoveryNotice)).FontSize(13).Padding(6, 16)
	}
	if a.importError != nil {
		ui.Text(c, a.tr("导入拒绝，旧文件和任务库未修改：%s", a.importError.Error())).FontSize(13).TextColor(porcelain.Danger).Padding(6, 16)
	}
	if a.historyError != nil {
		ui.Text(c, a.tr("运行记录不可用或未保存；文件执行结果仍有效：")+a.historyError.Error()).FontSize(13).TextColor(porcelain.Danger).Padding(6, 16)
	}
	if a.watchPhase == watchesPaused {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(6, 16).Background(ribbonWarnSoft).BorderWidth(0, 0, 1, 0).BorderColor(porcelain.Border).Children(func() {
			ui.Text(c, a.tr("自动触发已暂停")).FontSize(13).Grow(1)
			porcelainButton(c, a.tr("恢复自动触发")).Padding(3, 10).FontSize(12).Disabled(!a.canStartRun()).OnClick(a.resumeWatches)
		})
	}
}

func (a *application) taskTriggerText(t taskconfig.Task) string {
	switch t.Trigger.Kind {
	case "watch":
		return a.tr("监视")
	case "scheduled":
		if t.Trigger.CronExpression != nil {
			return a.tr("定时（%s）", *t.Trigger.CronExpression)
		}
		return a.tr("定时")
	default:
		return a.tr("手动")
	}
}

func hasLegacyRegexRules(t taskconfig.Task) bool {
	for _, d := range t.Destinations {
		specs, err := filefilter.Proposals(t, d.ID)
		if err == nil && len(specs) > 0 {
			return true
		}
	}
	return false
}

func (a *application) selectedTaskDetailView(c *ui.Context, t taskconfig.Task, width float32) {
	id := t.ID
	now := time.Now()
	running := a.isTaskRunning(id)
	status, healthColor := a.taskHealth(t)
	result := a.results[id]
	kindTag := "SYNC"
	kindColor := ribbonBlue
	if t.Kind == taskconfig.Moving {
		kindTag = "MOVE"
		kindColor = ribbonMove
	}

	editingDest := a.cards.editor && a.cards.destinations && a.manual.id == id

	centerCol := func() {
		renderHero := func() {
			heroStatusColor := marathonDarkMuted
			if healthColor == porcelain.Danger || healthColor == porcelain.Warning {
				heroStatusColor = healthColor
			} else if healthColor == ribbonBlue {
				heroStatusColor = marathonAccent
			} else if healthColor == porcelain.Text {
				heroStatusColor = ribbonSuccess
			}
			ctaLabel := "▶ " + a.tr("运行")
			ctaDanger := false
			ctaDisabled := !a.canStartRun() || len(t.Destinations) == 0
			onCTA := func() { a.runCard(id) }
			if running {
				ctaLabel = "■ " + a.tr("停止")
				ctaDanger = true
				ctaDisabled = a.run.stopping()
				onCTA = a.stopManual
			}

			marathonInvNotchCard(c, func() {
				ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Text(c, t.Name).FontSize(20).FontWeight(700).TextColor(marathonWhite).SingleLine().Ellipsis("…").Tooltip(t.Name)
					marathonBadge(c, kindTag, kindColor, marathonWhite)
					if parent, hasParent := a.findCascadeParent(t); hasParent {
						parentID := parent.ID
						ui.ButtonBase(c).Role(ui.RoleLink).Label("↳ " + a.tr("接力自 %s", parent.Name)).Background(ui.Transparent).Children(func() {
							ui.Text(c, "↳ "+a.tr("接力自 %s", parent.Name)).FontSize(12).TextColor(marathonAccent)
						}).Disabled(!a.canSwitchTask()).OnClick(func() { a.selectManual(parentID) })
					}
				})
				ui.Text(c, t.SourcePath).Font("Consolas").FontSize(13).TextColor(marathonDarkMuted).FillWidth().SingleLine().Ellipsis("…").Tooltip(t.SourcePath)
				ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, a.taskTriggerText(t)).FontSize(12).TextColor(marathonDarkMuted)
					ui.Text(c, "·").FontSize(12).TextColor(marathonDarkMuted)
					ui.Text(c, status).FontSize(12).FontWeight(600).TextColor(heroStatusColor)
					if w := a.watches[id]; w != nil && w.ticket.phase == watchFailed {
						ui.Text(c, "· "+a.tr("触发器异常")).FontSize(12).TextColor(porcelain.Warning).Tooltip(a.render(w.status))
					}
				})
			}, func() {
				marathonDarkButton(c, a.tr("编辑任务")).Disabled(!a.canEditTask(id)).OnClick(func() { a.editCard(id, "") })
				marathonDarkToggle(c, a.tr("源预览"), a.sourcePreview.open).Disabled(!a.canEditTask(id) && !a.sourcePreview.open && !(editingDest && !a.configBusy())).OnClick(func() {
					if a.manual.id != id && a.canSwitchTask() {
						a.selectManual(id)
					}
					a.sourcePreview.open = !a.sourcePreview.open
				})
			}, ctaLabel, ctaDanger, ctaDisabled, onCTA)

			// Unconfirmed regex / request issue strip
			if _, reqErr := a.tasks.Request(t); reqErr != nil {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(8, 16).Background(ribbonWarnSoft).Border(1, porcelain.Border).DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 4, H: r.H}, porcelain.Warning, 0)
				}).Children(func() {
					ui.Text(c, a.tr("此任务不可运行或编辑: ")+reqErr.Error()).FontSize(12).TextColor(porcelain.Warning).Grow(1)
					if hasLegacyRegexRules(t) {
						porcelainButton(c, a.tr("旧正则迁移")).Padding(3, 10).FontSize(12).Disabled(!a.canEditTask(id)).OnClick(func() {
							a.selectManual(id)
							a.beginRegexMigration()
						})
					}
				})
			}
		}

		if editingDest {
			ui.Column(c).FillWidth().Padding(16, 20, 14, 20).Gap(8).Children(renderHero)
			a.destinationWorkspaceView(c)
			return
		}

		porcelainScroll(c, &a.scrolls.taskDetail, func() {
			ui.Column(c).FillWidth().Padding(16, 20, 20, 20).Gap(12).Children(func() {
				renderHero()
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(4, 0, 0, 0).Children(func() {
					ui.Text(c, fmt.Sprintf("%s (%d)", a.tr("目标"), len(t.Destinations))).FontSize(13).FontWeight(700).TextColor(porcelain.TextMuted).Grow(1)
					porcelainButton(c, "+ "+a.tr("添加目标")).Disabled(!a.canEditTask(id)).OnClick(func() { a.openAddDestination(id) })
				})
				if len(t.Destinations) == 0 {
					ui.Column(c).FillWidth().Padding(28, 16).AlignItems(ui.Center).Gap(10).Background(marathonSoft).Border(1, porcelain.Border).Children(func() {
						if maidAvatar != nil {
							ui.Image(c, maidAvatar).Size(36, 36)
						}
						ui.Text(c, a.tr("尚未添加目标")).FontSize(14).TextColor(porcelain.TextMuted)
						ribbonInkButton(c, "+ "+a.tr("添加目标")).Disabled(!a.canEditTask(id)).OnClick(func() { a.openAddDestination(id) })
					})
					return
				}
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					for i, d := range t.Destinations {
						a.destinationRowCard(c, t, d, i, running, result, now)
					}
				})
			})
		}).Grow(1).Shrink(1).MinHeight(0).FillWidth()
	}

	if a.sourcePreview.open {
		if width >= 920 {
			ui.Row(c).Grow(1).FillWidth().Gap(0).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Children(centerCol)
				ui.Box(c).Width(1).FillHeight().Background(porcelain.Border)
				ui.Box(c).Width(296).FillHeight().Children(func() { a.sourcePreviewTaskPanel(c) })
			})
			return
		}
		ui.Column(c).Grow(1).FillWidth().Gap(0).Children(func() {
			ui.Column(c).Grow(1).FillWidth().Children(centerCol)
			ui.Box(c).Height(1).FillWidth().Background(porcelain.Border)
			ui.Box(c).Height(230).FillWidth().Children(func() { a.sourcePreviewTaskPanel(c) })
		})
		return
	}
	centerCol()
}

func (a *application) destinationRowCard(c *ui.Context, t taskconfig.Task, d taskconfig.Destination, idx int, running bool, result savedTaskResult, now time.Time) {
	id := t.ID
	did := d.ID
	r, ok := result.destinations[did]
	if running {
		if a.liveSnapshot.Active && a.liveSnapshot.TaskID == id {
			if liveRes, exists := a.liveSnapshot.Results[did]; exists {
				r, ok = liveRes, true
			}
		} else if a.manual.id == id && !a.manual.dirty {
			r, ok = a.manual.destinationResults[did]
		}
	}
	mark := destinationHealthColor(r, ok)
	if ok && r.State == syncengine.DestinationSkipped && result.outcome == "failed" {
		mark = porcelain.Danger
	}

	strategyLabel := "ADD-ONLY"
	strategyColor := ribbonBlue
	stripeColor := ribbonBlue
	if t.Kind == taskconfig.Moving {
		strategyLabel = "MOVE"
		strategyColor = ribbonMove
		stripeColor = ribbonMove
	} else if d.Strategy == taskconfig.Mirror {
		strategyLabel = "MIRROR"
		strategyColor = marathonMirror
		stripeColor = marathonMirror
	}

	modeText := a.tr("只增不删")
	if t.Kind == taskconfig.Moving {
		dirMode := "保留目录结构"
		if d.FlattenStructure {
			dirMode = "平铺到目标根目录"
		}
		colMode := "保留源"
		if d.CollisionPolicy == taskconfig.Suffix {
			colMode = "加编号"
		}
		modeText = a.tr(dirMode) + " · " + a.tr(colMode)
	} else if d.Strategy == taskconfig.Mirror {
		delMode := "回收站"
		if d.DeleteMode == taskconfig.Permanent {
			delMode = "永久删除"
		}
		modeText = a.tr(delMode)
	}

	metaParts := []string{a.filterSummary(d.Filters), modeText}
	if a.sourcePreview.phase == previewReady && a.sourcePreview.result != nil {
		if sel, exists := a.sourcePreview.result.Targets[did]; exists {
			metaParts = append(metaParts, a.tr("命中 %d", sel.Count))
		}
	}

	isOwner := a.sourcePreview.selectedPath != "" && a.sourcePreview.selectedOwners[did]
	interceptedBy := 0
	if a.sourcePreview.selectedPath != "" {
		interceptedBy = a.sourcePreview.selectedIntercepted[did]
	}

	// 1px light-gray border, #F4F5F2 resting bg, tint-only highlight (#E6FAFF / #FFF0F5)
	isLiveDestRunning := running && ok && r.State == syncengine.DestinationRunning
	cardBg := marathonSoft
	cardBorder := porcelain.Border
	if isOwner || isLiveDestRunning {
		cardBg = marathonAccentTint
	} else if interceptedBy > 0 {
		cardBg = marathonInterceptTint
	}

	destFrac := -1.0
	if isLiveDestRunning {
		destFrac = appcore.ComputeProgressFraction(r, a.liveSnapshot.Stopping || a.run.stopping())
	}

	card := ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(10).Padding(12, 14, 12, 18).Background(cardBg).Border(1, cardBorder).DrawOver(func(p *ui.Painter, rc ui.Rect) {
		p.Fill(ui.Rect{X: rc.X, Y: rc.Y, W: 6, H: rc.H}, stripeColor, 0)
	})
	card.Children(func() {
		if t.Kind == taskconfig.Moving {
			ui.Column(c).Width(24).AlignItems(ui.Center).Padding(2, 0).Children(func() {
				ui.Text(c, fmt.Sprintf("%02d", idx+1)).Font("Consolas").FontSize(14).FontWeight(700).TextColor(ribbonMove)
			})
		}
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, d.Name).FontSize(14).FontWeight(700).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(d.Name)
				marathonBadge(c, strategyLabel, strategyColor, marathonWhite)
				if isOwner {
					marathonBadge(c, "● "+a.tr("命中"), marathonAccent, marathonBlack)
				} else if interceptedBy > 0 {
					marathonBadge(c, a.tr("已被 %02d 拦截", interceptedBy), marathonMirror, marathonWhite)
				}
				children := a.findCascadeChildren(t, d)
				if len(children) > 0 {
					childID := children[0].ID
					ui.ButtonBase(c).Role(ui.RoleLink).Label("↳ " + a.tr("级联至 %s", children[0].Name)).Background(ui.Transparent).Children(func() {
						ui.Text(c, "↳ "+a.tr("级联至 %s", children[0].Name)).FontSize(12).TextColor(ribbonBlue)
					}).Disabled(!a.canSwitchTask()).OnClick(func() { a.selectManual(childID) })
				}
			})
			porcelainPath(c, d.Target.Path)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, strings.Join(metaParts, "  |  ")).FontSize(12).TextColor(porcelain.TextMuted).Shrink(0).Tooltip(a.ruleSummary(d.Filters))
				ui.Text(c, "·").FontSize(12).TextColor(porcelain.TextMuted).Shrink(0)
				summary := a.destinationStatus(r, ok, now)
				tooltip := summary
				if ok && r.State != syncengine.DestinationWaiting {
					tooltip = summary + " · " + a.tr("点击查看同步日志")
				}
				ui.ButtonBase(c).Role(ui.RoleLink).Label(summary).Shrink(1).MinWidth(0).Justify(ui.Start).Background(ui.Transparent).Tooltip(tooltip).Children(func() {
					ui.Text(c, summary).FontSize(12).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…").Underline().TextColor(mark)
				}).OnClick(func() { a.openDestinationLog(id, did) })
			})
			if isLiveDestRunning {
				marathonProgressBar(c, destFrac, marathonLightCtrl, marathonAccent, marathonBlack, 8).FillWidth()
			}
		})

		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
			if t.Kind == taskconfig.Moving {
				canUp := idx > 0 && !syncengine.IsAllFileRules(d.Filters) && !syncengine.IsAllFileRules(t.Destinations[idx-1].Filters)
				canDown := idx+1 < len(t.Destinations) && !syncengine.IsAllFileRules(d.Filters) && !syncengine.IsAllFileRules(t.Destinations[idx+1].Filters)
				porcelainCompactButton(c, "↑").Padding(0, 8).Tooltip(a.tr("上移")).Disabled(!a.canEditTask(id) || !canUp).OnClick(func() { a.reorderSavedDestination(id, did, -1) })
				porcelainCompactButton(c, "↓").Padding(0, 8).Tooltip(a.tr("下移")).Disabled(!a.canEditTask(id) || !canDown).OnClick(func() { a.reorderSavedDestination(id, did, 1) })
			}
			porcelainCompactButton(c, a.tr("编辑")).Tooltip(a.tr("编辑目标") + " " + d.Name).Disabled(!a.canEditTask(id)).OnClick(func() { a.editCard(id, did) })
			porcelainCompactButton(c, a.tr("删除")).Tooltip(a.tr("移除目标（仅配置）") + " " + d.Name).Disabled(!a.canEditTask(id)).OnClick(func() { a.deleteSavedDestination(id, did) })
		})
	})
}

func (a *application) globalExecutionBanner(c *ui.Context, width float32) {
	snap := a.liveSnapshot
	stopping := a.run.stopping() || snap.Stopping
	isWarn := stopping || snap.WaitingConfirm

	stripe := marathonAccent
	badgeBg := marathonAccent
	badgeFg := marathonBlack
	if isWarn {
		stripe = porcelain.Warning
		badgeBg = porcelain.Warning
	}

	banner := ui.Column(c).FillWidth().Background(marathonBlack2).BorderWidth(0, 0, 1, 0).BorderColor(marathonBlackLine).DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 4, H: r.H}, stripe, 0)
	})
	banner.Children(func() {
		if snap.TaskID == "" {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(8, 16).Children(func() {
				activity := a.render(a.watchActivity)
				if a.run.stopping() {
					activity = a.render(a.run.status)
				}
				ui.Text(c, activity).FontSize(12).TextColor(marathonWhite).Grow(1)
				if a.batch.phase == batchServing {
					ui.Text(c, a.tr("批次余下 %d 项", len(a.batch.pending))).FontSize(12).TextColor(marathonDarkMuted)
				}
				marathonSolidDangerButton(c, a.tr("停止")).Disabled(a.run.stopping()).OnClick(a.stopManual)
			})
			return
		}

		stageText := a.tr(snap.Stage)
		if stageText == "" {
			stageText = a.tr("正在运行")
		}
		etaText := a.bannerETAText(snap, stopping)
		pctText := a.tr("扫描中")
		if stopping {
			pctText = a.tr("停止中")
		} else if snap.WaitingConfirm {
			pctText = a.tr("已暂停")
		} else if snap.Fraction >= 0 {
			pctText = fmt.Sprintf("%d%%", int(math.Round(snap.Fraction*100)))
		}

		leftDetail, rightDetail := a.bannerDetailLines(snap, stopping)

		ui.Column(c).FillWidth().Padding(9, 16).Gap(6).Children(func() {
			// Row 1: Stage badge, task & target identity, elapsed/ETA, drawer & stop buttons
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).Gap(8).Children(func() {
				marathonBadge(c, stageText, badgeBg, badgeFg)
				ui.ButtonBase(c).Role(ui.RoleLink).Label(snap.TaskName).Background(ui.Transparent).Children(func() {
					ui.Text(c, snap.TaskName).FontSize(14).FontWeight(700).TextColor(marathonWhite).SingleLine().Ellipsis("…")
				}).OnClick(func() {
					a.settingsOpen = false
					a.topologyOpen = false
					a.historyOpen = false
					if a.manual.id != snap.TaskID && !a.manual.dirty && !a.cards.editor {
						a.selectManual(snap.TaskID)
					}
				})
				if snap.TotalDests > 0 && snap.CurrentDestName != "" {
					ui.Text(c, a.tr("目标 %d/%d: %s", snap.CurrentDestIndex+1, snap.TotalDests, snap.CurrentDestName)).FontSize(12).TextColor(marathonDarkMuted)
				}
				if snap.BatchTotal > 1 {
					ui.Text(c, a.tr("批次 %d/%d", snap.BatchIndex, snap.BatchTotal)).Font("Consolas").FontSize(12).TextColor(marathonDarkMuted)
				} else if snap.Origin != "" && snap.Origin != appcore.OriginManual {
					ui.Text(c, a.tr(string(snap.Origin))).Font("Consolas").FontSize(12).TextColor(marathonDarkMuted)
				}
				ui.Box(c).Grow(1)
				ui.Text(c, a.tr("已用 %s", appcore.FormatElapsedMMSS(snap.Elapsed))).Font("Consolas").FontSize(12).TextColor(marathonDarkMuted)
				ui.Text(c, etaText).Font("Consolas").FontSize(12).TextColor(marathonWhite)
				drawerLabel := a.tr("详情 ⌄")
				if a.liveDrawerOpen {
					drawerLabel = a.tr("收起 ⌃")
				}
				marathonDarkToggle(c, drawerLabel, a.liveDrawerOpen).Height(28).OnClick(func() {
					a.liveDrawerOpen = !a.liveDrawerOpen
				})
				stopLabel := a.tr("停止")
				if stopping {
					stopLabel = a.tr("停止中…")
				}
				marathonSolidDangerButton(c, stopLabel).Disabled(stopping).OnClick(a.stopManual)
			})

			// Row 2: 8px Pitch-Black track + #00D4FF fill progress bar + percentage
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
				marathonProgressBar(c, snap.Fraction, marathonBlack, badgeBg, marathonBlackLine, 8).Grow(1)
				ui.Text(c, pctText).Font("Consolas").FontSize(12).FontWeight(700).TextColor(badgeBg).Shrink(0)
			})

			// Row 3: Current path/substage + counters/rate
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Row(c).Grow(1).Shrink(1).MinWidth(0).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, leftDetail).Font("Consolas").FontSize(12).TextColor(marathonWhite).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…")
					if !stopping && !snap.WaitingConfirm && snap.SubStage != "" {
						ui.Text(c, a.tr(snap.SubStage)).FontSize(11).TextColor(marathonAccent).Shrink(0)
					}
					if !stopping && snap.Stalled {
						ui.Text(c, a.tr("写入/刷盘中…")).FontSize(11).TextColor(porcelain.Warning).Shrink(0)
					}
				})
				if rightDetail != "" {
					ui.Text(c, rightDetail).Font("Consolas").FontSize(12).TextColor(marathonDarkMuted).Shrink(0)
				}
			})
		})

		if a.liveDrawerOpen {
			ui.Box(c).Height(1).FillWidth().Background(porcelain.Border)
			ui.Column(c).FillWidth().Height(200).Background(marathonWhite).Children(func() {
				if width >= 860 {
					ui.Row(c).Fill().Gap(0).Children(func() {
						ui.Column(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Children(func() {
							a.liveDrawerDestinations(c, snap)
						})
						ui.Box(c).Width(1).FillHeight().Background(porcelain.Border)
						ui.Column(c).Grow(1).Shrink(1).MinWidth(0).FillHeight().Children(func() {
							a.liveDrawerEvents(c, snap)
						})
					})
				} else {
					ui.Row(c).FillWidth().Padding(6, 12).Background(marathonSoft).BorderWidth(0, 0, 1, 0).BorderColor(porcelain.Border).Children(func() {
						marathonSegmentedTrack(c, func() {
							porcelainCompactSegment(c, a.tr("目标进度"), !a.liveDrawerTabEvents).OnClick(func() { a.liveDrawerTabEvents = false })
							porcelainCompactSegment(c, a.tr("实时活动"), a.liveDrawerTabEvents).OnClick(func() { a.liveDrawerTabEvents = true })
						})
					})
					ui.Column(c).Grow(1).Shrink(1).MinHeight(0).FillWidth().Children(func() {
						if a.liveDrawerTabEvents {
							a.liveDrawerEvents(c, snap)
						} else {
							a.liveDrawerDestinations(c, snap)
						}
					})
				}
			})
		}
	})
}

func (a *application) bannerETAText(snap appcore.LiveRunSnapshot, stopping bool) string {
	switch {
	case stopping:
		return a.tr("正在中止…")
	case snap.WaitingConfirm || snap.ETAMode == "paused":
		return a.tr("计时已暂停")
	case snap.ETAMode == "scanning":
		return a.tr("扫描中…")
	case !snap.HasETA:
		return a.tr("正在估算…")
	case snap.ETAMode == "verify":
		return a.tr("核对剩余 %s", appcore.FormatETADuration(snap.ETA))
	default:
		return a.tr("预计剩余 %s", appcore.FormatETADuration(snap.ETA))
	}
}

func (a *application) bannerDetailLines(snap appcore.LiveRunSnapshot, stopping bool) (left, right string) {
	if stopping {
		return a.tr("正在停止并清理临时文件…"), ""
	}
	p := snap.Progress
	if snap.WaitingConfirm {
		return a.tr("待移除 %d 个多余文件", p.PlannedRemoveFiles), ""
	}
	left = snap.CurrentPath
	if left == "" {
		left = a.tr(snap.Stage)
	}
	switch {
	case snap.Stage == "扫描源文件夹" || snap.Stage == "扫描目标目录":
		right = a.tr("已发现 %d 文件 · %d 目录 · %s", p.ScanFiles, p.ScanDirs, appcore.FormatBytesHuman(p.ScanBytes))
	case snap.Stage == "校验源文件身份":
		right = fmt.Sprintf("%d / %d", p.Copied, p.Total)
	case snap.Stage == "移除多余文件" || snap.Stage == "清理多余空目录":
		right = a.tr("已移除 %d/%d 文件 · %d/%d 空目录", p.Removed, p.PlannedRemoveFiles, p.RemovedDirs, p.PlannedRemoveDirs)
	case p.Total > 0:
		done := appcore.DestinationDoneFiles(p)
		parts := []string{
			fmt.Sprintf("%d/%d %s", done, p.Total, a.tr("文件")),
			fmt.Sprintf("%s/%s", appcore.FormatBytesHuman(p.ProcessedBytes), appcore.FormatBytesHuman(p.TotalBytes)),
			appcore.FormatRateHuman(snap.ByteRateBps),
		}
		if p.Deferred > 0 {
			parts = append(parts, a.tr("延迟 %d", p.Deferred))
		}
		if p.Failed > 0 {
			parts = append(parts, a.tr("失败 %d", p.Failed))
		}
		right = strings.Join(parts, " · ")
	}
	return left, right
}

func (a *application) liveDrawerDestinations(c *ui.Context, snap appcore.LiveRunSnapshot) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Padding(6, 12).Background(ribbonSidebarBg).BorderWidth(0, 0, 1, 0).BorderColor(porcelain.Border).Children(func() {
		ui.Text(c, fmt.Sprintf("%s (%d)", a.tr("目标执行进度"), len(snap.Destinations))).FontSize(12).FontWeight(600).Grow(1)
	})
	porcelainScroll(c, &a.scrolls.liveDestList, func() {
		ui.Column(c).FillWidth().Gap(0).Children(func() {
			now := time.Now()
			for i, d := range snap.Destinations {
				res := d.Result
				rowBg := porcelain.Surface
				stateColor := porcelain.TextMuted
				if res.State == syncengine.DestinationRunning {
					rowBg = ribbonBlueSoft
					stateColor = ribbonBlue
				} else if res.State == syncengine.DestinationSucceeded || res.State == syncengine.DestinationNoMatches {
					stateColor = porcelain.Success
				} else if res.State == syncengine.DestinationFailed {
					stateColor = porcelain.Danger
				} else if res.State != syncengine.DestinationWaiting {
					stateColor = porcelain.Warning
				}
				ui.Column(c).FillWidth().Padding(6, 12).Gap(3).Background(rowBg).BorderWidth(0, 0, 1, 0).BorderColor(porcelain.Border).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Text(c, fmt.Sprintf("%02d %s", i+1, d.Name)).FontSize(12).FontWeight(600).Grow(1).Shrink(1).MinWidth(0).SingleLine().Ellipsis("…")
						ui.Text(c, a.destinationStatus(res, res.State != syncengine.DestinationWaiting, now)).Font("Consolas").FontSize(12).TextColor(stateColor).Shrink(0)
					})
					if res.State == syncengine.DestinationRunning {
						ui.Progress(c, d.Fraction).Height(4).FillWidth()
					}
				})
			}
		})
	}).Grow(1).Shrink(1).MinHeight(0).FillWidth()
}

func (a *application) liveDrawerEvents(c *ui.Context, snap appcore.LiveRunSnapshot) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(5, 12).Background(ribbonSidebarBg).BorderWidth(0, 0, 1, 0).BorderColor(porcelain.Border).Children(func() {
		ui.Text(c, a.tr("实时活动（内存缓冲）")).FontSize(12).FontWeight(600).Grow(1)
		porcelainCompactButton(c, a.tr("复制")).Height(22).Padding(0, 8).OnClick(func() {
			var lines []string
			for _, ev := range snap.Events {
				lines = append(lines, ev.At.Local().Format("15:04:05")+"  "+a.render(ev.Message))
			}
			if a.window != nil && len(lines) > 0 {
				mygo.Clipboard.WriteText(strings.Join(lines, "\n"))
			}
		})
	})
	porcelainScroll(c, &a.scrolls.liveEvents, func() {
		ui.Column(c).FillWidth().Gap(0).Children(func() {
			for i := len(snap.Events) - 1; i >= 0; i-- {
				ev := snap.Events[i]
				fg := porcelain.Text
				if ev.Level == appcore.LiveEventWarn {
					fg = porcelain.Warning
				} else if ev.Level == appcore.LiveEventError {
					fg = porcelain.Danger
				}
				ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(8).Padding(5, 12).BorderWidth(0, 0, 1, 0).BorderColor(porcelain.Border).Children(func() {
					ui.Text(c, ev.At.Local().Format("15:04:05")).Font("Consolas").FontSize(12).TextColor(porcelain.TextMuted).Shrink(0)
					ui.Text(c, a.render(ev.Message)).FontSize(12).TextColor(fg).Grow(1).Shrink(1).MinWidth(0)
				})
			}
		})
	}).Grow(1).Shrink(1).MinHeight(0).FillWidth()
}
