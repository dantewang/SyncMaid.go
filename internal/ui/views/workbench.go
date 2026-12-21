package views

import (
	"fmt"

	"syncmaid/internal/appcore"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"
	"syncmaid/internal/ui/widgets"

	"github.com/egoist/mygo/ui"
)

func renderWorkbenchView(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	w, _ := c.Size()
	listW := s.Geometry.TaskListWidth
	if w < 1040 {
		listW = 228
	}

	if st.DryRun.Active && w < 1080 {
		// Collapse left task list to reclaim width; stack editor + live dry-run preview on narrow windows.
		ui.Column(c).Key("workbench-split-narrow").WidthPercent(100).Grow(1).Basis(0).Clip().Children(func() {
			renderTaskEditorColumn(c, s, st, act, w)
			renderDryRunPanel(c, s, st, act, false)
		})
		return
	}

	editorW := w
	if st.DryRun.Active {
		editorW = w * 0.55
	}

	ui.Row(c).Key("workbench-split").WidthPercent(100).Grow(1).Basis(0).Clip().Children(func() {
		if !st.DryRun.Active {
			renderTaskListColumn(c, s, st, act, listW)
		}
		renderTaskEditorColumn(c, s, st, act, editorW)
		if st.DryRun.Active {
			renderDryRunPanel(c, s, st, act, true)
		}
	})
}

func renderTaskListColumn(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions, width float32) {
	var tasks []taskconfig.Task
	if st.Library != nil {
		tasks = st.Library.Tasks
	}

	ui.Column(c).
		Key("task-list-col").
		Width(width).
		HeightPercent(100).
		Background(s.Colors.Surface).
		BorderWidth(0, s.Geometry.BorderWidth, 0, 0).
		BorderColor(s.Colors.BorderHairline).
		Transition(s.Motion.PaneSlideLeft).
		Children(func() {
			ui.Row(c).
				WidthPercent(100).
				Padding(s.Space(2.5), s.Space(3)).
				BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
				BorderColor(s.Colors.BorderHairline).
				AlignItems(ui.Center).
				Justify(ui.SpaceBetween).
				Children(func() {
					ui.Text(c, fmt.Sprintf("%s (%d)", act.tr("任务"), len(tasks))).
						Font(s.FontSans).
						FontSize(12).
						Bold().
						TextColor(s.Colors.TextPrimary)
					if kit.Button(c, s, act.tr("+ 新建"), kit.BtnPrimary, kit.ButtonOpts{
						Small:    true,
						Disabled: st.LoadErr != nil || st.IsLiveRunning(),
					}).Clicked() && act.OnNewTask != nil {
						act.OnNewTask()
					}
				})

			ui.Scroll(c).WidthPercent(100).Grow(1).Basis(0).Children(func() {
				ui.Column(c).WidthPercent(100).Children(func() {
					if len(tasks) == 0 {
						ui.Column(c).WidthPercent(100).Padding(s.Space(5), s.Space(3)).AlignItems(ui.Center).Gap(s.Space(2)).Children(func() {
							ui.Text(c, act.tr("暂无同步任务")).Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextMuted)
						})
						return
					}
					for _, t := range tasks {
						active := st.Draft != nil && st.Draft.ID == t.ID
						dirty := active && st.Draft.Dirty
						lastRec, hasLast := st.History.Latest[t.ID]
						lastTime := ""
						if hasLast && !lastRec.Started.IsZero() {
							lastTime = lastRec.Started.Format("15:04")
						}
						ev := widgets.TaskRow(c, s, widgets.TaskRowProps{
							Task:        t,
							Active:      active,
							Dirty:       dirty,
							Running:     st.IsTaskRunning(t.ID),
							LastOutcome: lastRec.Outcome,
							LastTime:    lastTime,
							HasLastRun:  hasLast,
							TriggerText: formatTriggerSummary(t.Trigger, act.tr),
							T:           act.tr,
						})
						if ev.Selected && act.OnSelectTask != nil {
							act.OnSelectTask(t.ID)
						}
					}
				})
			})
		})
}

func renderTaskEditorColumn(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions, winW float32) {
	ui.Scroll(c).Key("task-editor-col").Grow(1).Basis(0).HeightPercent(100).Transition(s.Motion.PaneGlide).Children(func() {
		ui.Column(c).
			WidthPercent(100).
			Padding(s.Space(4), s.Space(5)).
			Gap(s.Space(3.5)).
			Children(func() {
				// Plate 02: Docked Live Telemetry & Per-Destination Live Table
				if st.IsLiveRunning() {
					renderLiveRunPanel(c, s, st, act)
				}

				if st.Draft == nil {
					ui.Column(c).WidthPercent(100).Padding(s.Space(8)).AlignItems(ui.Center).Gap(s.Space(2.5)).Children(func() {
						ui.Text(c, act.tr("选择左侧任务，或新建同步任务")).
							Font(s.FontSans).
							FontSize(13).
							TextColor(s.Colors.TextMuted)
						if kit.Button(c, s, act.tr("+ 新建任务"), kit.BtnPrimary, kit.ButtonOpts{Disabled: st.LoadErr != nil || st.IsLiveRunning()}).Clicked() && act.OnNewTask != nil {
							act.OnNewTask()
						}
					})
					return
				}

				d := st.Draft
				running := st.IsLiveRunning()
				canEditTask := !running && !d.HasUnknownFields && st.LoadErr == nil
				title := d.Name
				if title == "" {
					title = act.tr("未命名任务")
				}
				kindTag := "SYNC"
				kindTone := kit.ToneNeutral
				if d.Kind == taskconfig.Moving {
					kindTag = "MOVE"
					kindTone = kit.ToneMove
				}

				kit.SectionBar(c, s, func() {
					ui.Text(c, title).Font(s.FontSans).FontSize(15).Bold().TextColor(s.Colors.TextPrimary).SingleLine().Ellipsis("…")
					kit.Tag(c, s, kindTag, kindTone, false)
					if d.Dirty {
						kit.Tag(c, s, act.tr("未保存更改"), kit.ToneWarn, false)
					}
					if d.HasUnknownFields {
						kit.Tag(c, s, "LOCKED", kit.ToneDanger, false)
					}
					if len(d.Destinations) == 0 && !d.IsNew {
						kit.Tag(c, s, "NO-OP", kit.ToneNeutral, false)
					}
				}, func() {
					if d.Dirty && !d.IsNew {
						if kit.Button(c, s, act.tr("放弃"), kit.BtnGhost, kit.ButtonOpts{Small: true, Disabled: running}).Clicked() && act.OnDiscardDraft != nil {
							act.OnDiscardDraft()
						}
					}
					if d.Dirty || st.EditingTaskInfo || st.EditingDestID != "" {
						if kit.Button(c, s, act.tr("保存任务"), kit.BtnSecondary, kit.ButtonOpts{
							Small:    true,
							Disabled: !canEditTask,
						}).Clicked() && act.OnSaveDraft != nil {
							act.OnSaveDraft()
						}
					}
					if !d.IsNew {
						editBtnLabel := act.tr("编辑任务")
						if st.EditingTaskInfo && !running {
							editBtnLabel = act.tr("收起编辑")
						}
						if kit.Button(c, s, editBtnLabel, kit.BtnSecondary, kit.ButtonOpts{
							Small:    true,
							Disabled: !canEditTask,
						}).Clicked() && act.OnToggleEditTask != nil {
							act.OnToggleEditTask()
						}
					}
					if st.DryRun.Active {
						if kit.Button(c, s, act.tr("关闭预览"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnCloseDryRun != nil {
							act.OnCloseDryRun()
						}
					} else {
						if kit.Button(c, s, act.tr("扫描预览"), kit.BtnSecondary, kit.ButtonOpts{
							Small:    true,
							Disabled: d.SourcePath == "",
						}).Clicked() && act.OnOpenDryRun != nil {
							act.OnOpenDryRun()
						}
					}
					if !d.IsNew {
						if kit.Button(c, s, act.tr("▶ 运行"), kit.BtnPrimary, kit.ButtonOpts{
							Small:    true,
							Disabled: d.HasUnknownFields || running || st.LoadErr != nil,
						}).Clicked() && act.OnRunTask != nil {
							act.OnRunTask(d.ID)
						}
						if kit.Button(c, s, act.tr("删除"), kit.BtnGhost, kit.ButtonOpts{
							Small:    true,
							Disabled: !canEditTask,
						}).Clicked() && act.OnRequestDelete != nil {
							act.OnRequestDelete(state.DeleteTask, d.ID, 0, title)
						}
					}
				})

				if running {
					kit.Strip(c, s, kit.ToneAqua, func() {
						ui.Text(c, act.tr("任务运行中，已锁定任务与目标编辑及保存。")).
							Font(s.FontSans).
							FontSize(12).
							TextColor(s.Colors.TextPrimary)
					}, nil)
				}

				if d.ValidationErr != "" {
					kit.Strip(c, s, kit.ToneDanger, func() {
						ui.Text(c, d.ValidationErr).Font(s.FontSans).FontSize(12).TextColor(s.Colors.Danger)
					}, nil)
				}

				if d.HasUnknownFields {
					kit.Strip(c, s, kit.ToneWarn, func() {
						ui.Text(c, act.tr("此任务包含当前版本未实现的 JSON 字段，已锁定为只读保护状态。")).
							Font(s.FontSans).
							FontSize(12).
							TextColor(s.Colors.Warning)
					}, nil)
				}

				// Basic Info Summary OR In-place Task Info Editor
				showTaskEditor := (st.EditingTaskInfo || d.IsNew) && !running && !d.HasUnknownFields
				ui.Column(c).Key("task-info-slot").WidthPercent(100).Clip().Transition(s.Motion.LayoutShift).Children(func() {
					if showTaskEditor {
						renderTaskInfoEditorCard(c, s, d, winW, act)
					} else {
						renderTaskBasicSummary(c, s, d, act.tr)
					}
				})

				// Clickable Last Run Result Strip
				if !d.IsNew {
					ui.Box(c).Key("last-run-slot").WidthPercent(100).Transition(s.Motion.LayoutShift).Children(func() {
						renderLastRunStrip(c, s, st, d.ID, act)
					})
				}

				// Destinations Header
				kit.SectionBar(c, s, func() {
					ui.Text(c, fmt.Sprintf("%s (%d)", act.tr("目标目录"), len(d.Destinations))).
						Font(s.FontMono).
						FontSize(11).
						FontWeight(600).
						TextColor(s.Colors.TextMuted)
				}, func() {
					if kit.Button(c, s, act.tr("+ 添加目标"), kit.BtnSecondary, kit.ButtonOpts{
						Small:    true,
						Disabled: !canEditTask,
					}).Clicked() {
						d.AddDestination()
						if len(d.Destinations) > 0 {
							st.EditingDestID = d.Destinations[len(d.Destinations)-1].ID
						}
						if act.OnDraftChanged != nil {
							act.OnDraftChanged()
						}
					}
				}).Key("dests-header").Transition(s.Motion.LayoutShift)

				if len(d.Destinations) == 0 {
					kit.Strip(c, s, kit.ToneNeutral, func() {
						ui.Text(c, act.tr("当前没有配置目标目录；保存后此任务将处于 No-op 状态且不注册自动触发。")).
							Font(s.FontSans).
							FontSize(12).
							TextColor(s.Colors.TextSecondary)
					}, nil).Key("dests-empty").Transition(s.Motion.LayoutShift)
				}

				for i := 0; i < len(d.Destinations); i++ {
					dd := &d.Destinations[i]
					canEditDest := canEditTask && !dd.HasUnknownFields
					expanded := st.EditingDestID == dd.ID && canEditDest
					ev := widgets.DestinationBlock(c, s, i, len(d.Destinations), d.Kind, dd, expanded, canEditDest, act.tr)
					if ev.ToggleEdit && act.OnToggleEditDest != nil {
						act.OnToggleEditDest(dd.ID)
					}
					if ev.Changed {
						d.Dirty = true
						if act.OnDraftChanged != nil {
							act.OnDraftChanged()
						}
					}
					if ev.MoveUp {
						d.MoveDestination(i, -1)
						if act.OnDraftChanged != nil {
							act.OnDraftChanged()
						}
					}
					if ev.MoveDown {
						d.MoveDestination(i, 1)
						if act.OnDraftChanged != nil {
							act.OnDraftChanged()
						}
					}
					if ev.Duplicate {
						d.DuplicateDestination(i)
						if act.OnDraftChanged != nil {
							act.OnDraftChanged()
						}
					}
					if ev.Remove && act.OnRequestDelete != nil {
						act.OnRequestDelete(state.DeleteDestination, dd.ID, i, dd.Name)
					}
					if ev.BrowseTarget && act.OnBrowseDest != nil {
						act.OnBrowseDest(i)
					}
					if ev.OpenRegex && act.OnOpenRegexReview != nil {
						act.OnOpenRegexReview(d.ID, dd.ID)
					}
				}
			})
	})
}

func renderTaskBasicSummary(c *ui.Context, s *theme.Spec, d *state.TaskDraft, T func(string) string) {
	src := d.SourcePath
	if src == "" {
		src = "—"
	}
	trigText := T("手动")
	switch d.TriggerKind {
	case state.TriggerScheduled:
		trigText = fmt.Sprintf("%s · %s", T("定时"), d.CronExpr)
	case state.TriggerWatch:
		trigText = fmt.Sprintf("%s · %ss", T("监视"), d.SettleSeconds)
	}
	destSummary := fmt.Sprintf("%d %s", len(d.Destinations), T("目标"))

	ui.Row(c).
		Key("task-info-summary").
		WidthPercent(100).
		Background(s.Colors.Surface).
		Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
		Radius(s.Geometry.RadiusMD).
		Clip().
		Transition(s.Motion.PanelCollapse).
		Children(func() {
			summaryCell(c, s, T("源目录"), src, 2, true)
			summaryCell(c, s, T("触发方式"), trigText, 1, false)
			summaryCell(c, s, T("目标数量"), destSummary, 1, false)
		})
}

func summaryCell(c *ui.Context, s *theme.Spec, k, v string, grow float32, mono bool) {
	font := s.FontSans
	if mono {
		font = s.FontMono
	}
	ui.Column(c).
		Grow(grow).
		Basis(0).
		Padding(s.Space(2.5), s.Space(3)).
		BorderWidth(0, s.Geometry.BorderWidth, 0, 0).
		BorderColor(s.Colors.BorderHairline).
		Gap(3).
		Children(func() {
			ui.Text(c, k).Font(s.FontMono).FontSize(10).FontWeight(600).TextColor(s.Colors.TextMuted).SingleLine()
			ui.Text(c, v).Font(font).FontSize(12).TextColor(s.Colors.TextPrimary).SingleLine().TruncateMiddle()
		})
}

func renderLastRunStrip(c *ui.Context, s *theme.Spec, st *state.AppState, taskID taskconfig.ID, act Actions) {
	rec, ok := st.History.Latest[taskID]
	if !ok {
		kit.Strip(c, s, kit.ToneNeutral, func() {
			ui.Text(c, act.tr("尚无运行记录")).Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextMuted)
		}, nil)
		return
	}

	tone := outcomeTone(rec.Outcome)
	bg := s.Colors.Surface
	border := s.Colors.BorderHairline
	accent := s.Colors.BorderStrong
	outcomeLbl := act.tr("上次运行：完成")
	switch rec.Outcome {
	case appcore.OutcomeSucceeded:
		bg = s.Colors.SuccessSoft
		border = s.Colors.SuccessBorder
		accent = s.Colors.Success
		outcomeLbl = act.tr("上次运行：成功")
	case appcore.OutcomeFailed:
		bg = s.Colors.DangerSoft
		border = s.Colors.DangerBorder
		accent = s.Colors.Danger
		outcomeLbl = act.tr("上次运行：失败")
	case appcore.OutcomeStopped:
		bg = s.Colors.WarningSoft
		border = s.Colors.WarningBorder
		accent = s.Colors.Warning
		outcomeLbl = act.tr("上次运行：已停止")
	}

	var copied, unchanged, failed int
	for _, g := range rec.Goals {
		copied += g.Counts.Copied + g.Counts.Moved
		unchanged += g.Counts.Unchanged
		failed += g.Counts.Failed
	}
	ts := "—"
	if !rec.Started.IsZero() {
		ts = rec.Started.Format("2006-01-02 15:04")
	}
	detail := fmt.Sprintf("%s · %s %d · %s %d", ts, act.tr("复制"), copied, act.tr("未变"), unchanged)
	if failed > 0 {
		detail = fmt.Sprintf("%s · %s %d", detail, act.tr("失败"), failed)
	}
	if rec.Error != "" {
		sumKey, _ := appcore.ClassifySyncError(rec.Error)
		detail = fmt.Sprintf("%s · %s", detail, act.tr(sumKey))
	}

	btn := ui.ButtonBase(c).
		WidthPercent(100).
		Padding(s.Space(2.25), s.Space(3)).
		Background(bg).
		BorderWidth(s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.ActiveBarWidth).
		BorderColor(border).
		Radius(s.Geometry.RadiusMD).
		Cursor(ui.CursorPointer).
		Transition(s.Motion.ColorHover).
		Label(outcomeLbl).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: s.Geometry.ActiveBarWidth, H: r.H}, accent, 0)
		})

	btn.Children(func() {
		ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(s.Space(2)).Children(func() {
			ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Center).Gap(s.Space(2)).Children(func() {
				kit.StatusDot(c, s, tone)
				ui.Text(c, outcomeLbl).Font(s.FontSans).FontSize(12).Bold().TextColor(s.Colors.TextPrimary).SingleLine()
				ui.Text(c, detail).Font(s.FontMono).FontFeatures("tnum").FontSize(11.5).TextColor(s.Colors.TextSecondary).SingleLine().Ellipsis("…")
			})
			ui.Text(c, act.tr("查看记录 →")).Font(s.FontSans).FontSize(11.5).FontWeight(600).TextColor(s.Colors.BrandPrimary).SingleLine()
		})
	})

	if btn.Clicked() && act.OnJumpToHistoryRun != nil {
		act.OnJumpToHistoryRun(taskID, rec.ID)
	}
}

func renderTaskInfoEditorCard(c *ui.Context, s *theme.Spec, d *state.TaskDraft, winW float32, act Actions) {
	kit.Card(c, s, act.tr("编辑任务基本信息"), "", func() {
		cols := 3
		if winW < 1040 {
			cols = 2
		}
		ui.Grid(c).Columns(cols).Gap(s.Space(2.5)).WidthPercent(100).Children(func() {
			ui.Column(c).Gap(s.Space(1)).Children(func() {
				kit.FieldLabel(c, s, act.tr("任务名称"), "", "")
				if kit.TextInput(c, s, &d.Name, kit.InputOpts{ReadOnly: d.HasUnknownFields, Label: act.tr("任务名称")}).Changed() {
					d.Dirty = true
				}
			})
			ui.Column(c).Gap(s.Space(1)).Children(func() {
				kit.FieldLabel(
					c, s,
					act.tr("任务类型"),
					act.tr("Sync 与 Move 差异"),
					act.tr("Sync 保留源文件并向所有匹配目标复制；Move 按序号路由至首个匹配目标，校验发布后删除源文件。仅 0 个目标时可切换。"),
				)
				kindIdx := 0
				if d.Kind == taskconfig.Moving {
					kindIdx = 1
				}
				lockKind := !d.CanSwitchKind()
				seg := kit.Segmented(c, s, &kindIdx, []string{"Sync", "Move"}, true, lockKind, lockKind)
				if seg.Changed() && d.CanSwitchKind() {
					if kindIdx == 1 {
						d.Kind = taskconfig.Moving
					} else {
						d.Kind = taskconfig.Sync
					}
					d.Dirty = true
				}
			})
			ui.Column(c).ColumnSpan(1).Gap(s.Space(1)).Children(func() {
				widgets.TriggerControl(c, s, d, act.tr)
			})
		})

		ui.Column(c).WidthPercent(100).Gap(s.Space(1)).Children(func() {
			kit.FieldLabel(c, s, act.tr("源目录路径"), "", "")
			in, browseBtn := kit.PathInput(c, s, &d.SourcePath, act.tr("浏览…"), d.HasUnknownFields, false)
			in.Label(act.tr("源目录路径"))
			if in.Changed() {
				d.Dirty = true
			}
			if browseBtn.Clicked() && act.OnBrowseSource != nil {
				act.OnBrowseSource()
			}
		})
	}).Key("task-info-editor").Transition(s.Motion.PanelCollapse)
}

func renderLiveRunPanel(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	snap := st.LiveRun
	if snap == nil {
		return
	}
	if widgets.TelemetryBar(c, s, snap, act.tr) && act.OnStopRun != nil {
		act.OnStopRun()
	}

	// Per-destination live progress table
	if len(snap.Destinations) > 0 {
		ui.Column(c).
			WidthPercent(100).
			Background(s.Colors.Surface).
			Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
			Radius(s.Geometry.RadiusMD).
			Clip().
			Children(func() {
				ui.Row(c).
					WidthPercent(100).
					Padding(s.Space(1.75), s.Space(2.5)).
					Background(s.Colors.Subtle).
					BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
					BorderColor(s.Colors.BorderHairline).
					Children(func() {
						tableHeaderCell(c, s, "#", 36, false)
						tableHeaderCell(c, s, act.tr("目标"), 0, false)
						tableHeaderCell(c, s, act.tr("状态"), 120, false)
						tableHeaderCell(c, s, act.tr("复制"), 112, true)
						tableHeaderCell(c, s, act.tr("未变"), 64, true)
						tableHeaderCell(c, s, act.tr("已删除"), 112, true)
						tableHeaderCell(c, s, act.tr("延迟"), 56, true)
						tableHeaderCell(c, s, act.tr("失败"), 56, true)
					})
				for i, d := range snap.Destinations {
					bg := s.Colors.Surface
					if d.ID == snap.CurrentDestID {
						bg = s.Colors.AquaSoft
					}
					borderB := s.Geometry.BorderWidth
					if i == len(snap.Destinations)-1 {
						borderB = 0
					}
					ui.Row(c).
						WidthPercent(100).
						Padding(s.Space(1.75), s.Space(2.5)).
						Background(bg).
						BorderWidth(0, 0, borderB, 0).
						BorderColor(s.Colors.BorderHairline).
						AlignItems(ui.Center).
						Children(func() {
							tableCellMono(c, s, fmt.Sprintf("%02d", i+1), 36, false, s.Colors.TextMuted)
							ui.Text(c, d.Name).Font(s.FontSans).FontSize(12).Bold().TextColor(s.Colors.TextPrimary).Grow(1).Basis(0).SingleLine().Ellipsis("…")
							ui.Row(c).Width(120).Children(func() {
								kit.Tag(c, s, act.tr(string(d.Result.State)), destStateTone(d.Result.State), false)
							})
							p := d.Result.Progress
							tableCellMono(c, s, doneOfPlanned(p.Copied+p.Moved, p.PlannedCopyFiles), 112, true, s.Colors.TextPrimary)
							tableCellMono(c, s, fmt.Sprintf("%d", p.Unchanged), 64, true, s.Colors.TextSecondary)
							tableCellMono(c, s, removedCell(p), 112, true, s.Colors.TextSecondary)
							tableCellMono(c, s, fmt.Sprintf("%d", d.Result.Progress.Deferred), 56, true, s.Colors.Warning)
							tableCellMono(c, s, fmt.Sprintf("%d", d.Result.Progress.Failed), 56, true, s.Colors.Danger)
						})
				}
			})
	}

	// Collapsible milestone log stream
	if len(snap.Events) > 0 {
		kit.Card(c, s, fmt.Sprintf("%s (%d)", act.tr("实时里程碑事件"), len(snap.Events)), "", func() {
			ui.Row(c).WidthPercent(100).Justify(ui.End).Children(func() {
				lbl := act.tr("展开")
				if st.MilestonesExpanded {
					lbl = act.tr("收起")
				}
				if kit.Button(c, s, lbl, kit.BtnGhost, kit.ButtonOpts{Small: true}).Clicked() {
					st.MilestonesExpanded = !st.MilestonesExpanded
				}
			})
			maxShow := 3
			if st.MilestonesExpanded {
				maxShow = 24
			}
			start := len(snap.Events) - maxShow
			if start < 0 {
				start = 0
			}
			ui.Column(c).WidthPercent(100).Gap(3).Children(func() {
				for i := start; i < len(snap.Events); i++ {
					ev := snap.Events[i]
					msg := ev.Message.Render(act.Lookup)
					col := s.Colors.TextSecondary
					if ev.Level == appcore.LiveEventWarn {
						col = s.Colors.Warning
					} else if ev.Level == appcore.LiveEventError {
						col = s.Colors.Danger
					}
					line := fmt.Sprintf("%s  %s", ev.At.Format("15:04:05"), msg)
					ui.Text(c, line).Font(s.FontMono).FontFeatures("tnum").FontSize(11).TextColor(col).SingleLine().TruncateMiddle()
				}
			})
		})
	}
}

func tableHeaderCell(c *ui.Context, s *theme.Spec, text string, width float32, right bool) {
	el := ui.Text(c, text).Font(s.FontMono).FontSize(10.5).FontWeight(600).TextColor(s.Colors.TextMuted).SingleLine()
	if width > 0 {
		el.Width(width)
	} else {
		el.Grow(1).Basis(0)
	}
	if right {
		el.TextAlign(ui.End)
	}
}

func tableCellMono(c *ui.Context, s *theme.Spec, text string, width float32, right bool, col ui.Color) {
	el := ui.Text(c, text).Font(s.FontMono).FontFeatures("tnum").FontSize(11.5).TextColor(col).SingleLine()
	if width > 0 {
		el.Width(width)
	} else {
		el.Grow(1).Basis(0)
	}
	if right {
		el.TextAlign(ui.End)
	}
}

func formatTriggerSummary(tr taskconfig.Trigger, T func(string) string) string {
	switch tr.Kind {
	case "scheduled":
		if tr.CronExpression != nil {
			return T("定时") + " " + *tr.CronExpression
		}
		return T("定时")
	case "watch":
		if tr.SettleSeconds != nil {
			return fmt.Sprintf("%s %ds", T("监视"), *tr.SettleSeconds)
		}
		return T("监视")
	default:
		return T("手动")
	}
}

// doneOfPlanned renders a live counter as "done / planned" once the plan is
// known, so in-progress counts are not mistaken for the plan itself.
func doneOfPlanned(done, planned int) string {
	if planned > 0 {
		return fmt.Sprintf("%d / %d", done, planned)
	}
	return fmt.Sprintf("%d", done)
}

// removedCell shows deleted / planned only once the exact cleanup list exists.
// During copy, PlannedRemove* is just an estimate for the progress bar, so it
// is not shown as if it were the plan.
func removedCell(p syncengine.TransferProgress) string {
	done := p.Removed + p.RemovedDirs
	switch p.Stage {
	case "等待删除确认", "移除多余文件", "清理多余空目录":
		return doneOfPlanned(done, p.PlannedRemoveFiles+p.PlannedRemoveDirs)
	}
	return fmt.Sprintf("%d", done)
}
