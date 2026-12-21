package views

import (
	"fmt"
	"time"

	"syncmaid/internal/appcore"
	"syncmaid/internal/syncengine"
	"syncmaid/internal/taskconfig"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

func renderHistoryView(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	var tasks []taskconfig.Task
	if st.Library != nil {
		tasks = st.Library.Tasks
	}
	entries := state.FilteredHistory(st.History, st.LiveRun, st.HistoryFilter, tasks)
	if len(entries) > 0 && st.HistoryFilter.SelectedRunID == "" {
		st.HistoryFilter.SelectedRunID = entries[0].Record.ID
	}

	var selected *state.HistoryEntry
	for i := range entries {
		if entries[i].Record.ID == st.HistoryFilter.SelectedRunID {
			selected = &entries[i]
			break
		}
	}
	if selected == nil && len(entries) > 0 {
		selected = &entries[0]
		st.HistoryFilter.SelectedRunID = selected.Record.ID
	}

	ui.Row(c).WidthPercent(100).Grow(1).Basis(0).Children(func() {
		// Left list column
		ui.Column(c).
			Width(310).
			HeightPercent(100).
			Background(s.Colors.Surface).
			BorderWidth(0, s.Geometry.BorderWidth, 0, 0).
			BorderColor(s.Colors.BorderHairline).
			Children(func() {
				ui.Column(c).
					WidthPercent(100).
					Padding(s.Space(2.5), s.Space(3)).
					BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
					BorderColor(s.Colors.BorderHairline).
					Gap(s.Space(2)).
					Children(func() {
						ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
							catIdx := int(st.HistoryFilter.Category)
							seg := kit.Segmented(c, s, &catIdx, []string{act.tr("全部"), act.tr("异常"), act.tr("自动")}, false)
							if seg.Changed() {
								st.HistoryFilter.Category = state.HistoryCategory(catIdx)
							}
							if kit.Button(c, s, act.tr("刷新"), kit.BtnGhost, kit.ButtonOpts{Small: true}).Clicked() && act.OnRefreshHistory != nil {
								act.OnRefreshHistory()
							}
						})

						taskOpts := []kit.SelectOption[taskconfig.ID]{
							{Value: "", Label: act.tr("全部任务")},
						}
						for _, t := range tasks {
							taskOpts = append(taskOpts, kit.SelectOption[taskconfig.ID]{Value: t.ID, Label: t.Name})
						}
						kit.Select(c, s, &st.HistoryFilter.TaskID, taskOpts, 0, true)
					})

				ui.Scroll(c).WidthPercent(100).Grow(1).Basis(0).Children(func() {
					ui.Column(c).WidthPercent(100).Children(func() {
						if len(entries) == 0 {
							ui.Column(c).WidthPercent(100).Padding(s.Space(6), s.Space(3)).AlignItems(ui.Center).Children(func() {
								ui.Text(c, act.tr("暂无符合条件的运行记录")).Font(s.FontSans).FontSize(12).TextColor(s.Colors.TextMuted)
							})
							return
						}
						for _, entry := range entries {
							rec := entry.Record
							active := selected != nil && selected.Record.ID == rec.ID
							renderHistoryRow(c, s, entry, active, act.tr, func() {
								st.HistoryFilter.SelectedRunID = rec.ID
							})
						}
					})
				})
			})

		// Right diagnostic inspector
		ui.Scroll(c).Grow(1).Basis(0).HeightPercent(100).Children(func() {
			ui.Column(c).WidthPercent(100).Padding(s.Space(4), s.Space(5)).Gap(s.Space(3.5)).Children(func() {
				if selected == nil {
					ui.Text(c, act.tr("选择左侧运行记录查看详情")).Font(s.FontSans).FontSize(13).TextColor(s.Colors.TextMuted)
					return
				}
				rec := selected.Record
				kit.SectionBar(c, s, func() {
					ui.Column(c).Gap(2).Children(func() {
						ui.Row(c).AlignItems(ui.Center).Gap(s.Space(2)).Children(func() {
							ui.Text(c, rec.Name).Font(s.FontSans).FontSize(15).Bold().TextColor(s.Colors.TextPrimary)
							kit.Tag(c, s, act.tr(string(rec.Outcome)), outcomeTone(rec.Outcome), true)
							if selected.TaskDeleted {
								kit.Tag(c, s, act.tr("已删除任务"), kit.ToneWarn, false)
							}
						})
						meta := fmt.Sprintf("ID: %s · %s · %s", rec.ID, rec.Origin, rec.SourcePath)
						ui.Text(c, meta).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted).SingleLine().TruncateMiddle()
					})
				}, func() {
					if kit.Button(c, s, act.tr("打开记录文件"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnOpenHistoryFile != nil {
						act.OnOpenHistoryFile()
					}
				})

				if rec.Error != "" {
					sumKey, hintKey := appcore.ClassifySyncError(rec.Error)
					kit.Strip(c, s, kit.ToneDanger, func() {
						ui.Text(c, act.tr(sumKey)).Font(s.FontSans).FontSize(12).Bold().TextColor(s.Colors.Danger)
						if hintKey != "" {
							ui.Text(c, act.tr(hintKey)).Font(s.FontSans).FontSize(11.5).TextColor(s.Colors.TextSecondary)
						}
						ui.Text(c, "raw: "+rec.Error).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted)
					}, nil)
				}

				ui.Column(c).
					WidthPercent(100).
					Background(s.Colors.Surface).
					Border(s.Geometry.BorderWidth, s.Colors.BorderHairline).
					Radius(s.Geometry.RadiusMD).
					Clip().
					Children(func() {
						ui.Row(c).
							WidthPercent(100).
							Padding(s.Space(2), s.Space(3)).
							Background(s.Colors.Subtle).
							BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
							BorderColor(s.Colors.BorderHairline).
							Children(func() {
								tableHeaderCell(c, s, act.tr("目标"), 0, false)
								tableHeaderCell(c, s, act.tr("状态"), 120, false)
								tableHeaderCell(c, s, act.tr("复制"), 64, true)
								tableHeaderCell(c, s, act.tr("未变"), 64, true)
								tableHeaderCell(c, s, act.tr("已删除"), 64, true)
								tableHeaderCell(c, s, act.tr("延迟"), 56, true)
								tableHeaderCell(c, s, act.tr("失败"), 56, true)
							})
						for i, g := range rec.Goals {
							bg := s.Colors.Surface
							if st.HistoryFilter.HighlightDest != "" && g.ID == st.HistoryFilter.HighlightDest {
								bg = s.Colors.AquaSoft
							}
							borderB := s.Geometry.BorderWidth
							if i == len(rec.Goals)-1 {
								borderB = 0
							}
							ui.Column(c).WidthPercent(100).Background(bg).BorderWidth(0, 0, borderB, 0).BorderColor(s.Colors.BorderHairline).Children(func() {
								ui.Row(c).WidthPercent(100).Padding(s.Space(2), s.Space(3)).AlignItems(ui.Center).Children(func() {
									ui.Text(c, g.Name).Font(s.FontSans).FontSize(12).Bold().TextColor(s.Colors.TextPrimary).Grow(1).Basis(0).SingleLine().Ellipsis("…")
									ui.Row(c).Width(120).Children(func() {
										kit.Tag(c, s, act.tr(string(g.State)), destStateTone(g.State), false)
									})
									tableCellMono(c, s, fmt.Sprintf("%d", g.Counts.Copied+g.Counts.Moved), 64, true, s.Colors.TextPrimary)
									tableCellMono(c, s, fmt.Sprintf("%d", g.Counts.Unchanged), 64, true, s.Colors.TextSecondary)
									tableCellMono(c, s, fmt.Sprintf("%d", g.Counts.Removed+g.Counts.RemovedDirs), 64, true, s.Colors.TextSecondary)
									tableCellMono(c, s, fmt.Sprintf("%d", g.Counts.Deferred), 56, true, s.Colors.Warning)
									tableCellMono(c, s, fmt.Sprintf("%d", g.Counts.Failed), 56, true, s.Colors.Danger)
								})
								if g.Error != "" {
									sumKey, _ := appcore.ClassifySyncError(g.Error)
									ui.Row(c).WidthPercent(100).Padding(0, s.Space(3), s.Space(2), s.Space(3)).Children(func() {
										ui.Text(c, fmt.Sprintf("%s · %s", act.tr(sumKey), act.tr(g.Error))).
											Font(s.FontMono).
											FontSize(11).
											TextColor(s.Colors.Danger)
									})
								}
							})
						}
					})
			})
		})
	})
}

func renderHistoryRow(c *ui.Context, s *theme.Spec, entry state.HistoryEntry, active bool, T func(string) string, onClick func()) {
	rec := entry.Record
	btn := ui.ButtonBase(c).
		Key(rec.ID).
		WidthPercent(100).
		Padding(s.Space(2.5), s.Space(3)).
		BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
		BorderColor(s.Colors.BorderHairline).
		Cursor(ui.CursorPointer).
		Transition(s.Motion.ColorHover).
		Label(rec.Name)
	bg := s.Colors.Surface
	if active || btn.Hovered() {
		bg = s.Colors.Subtle
	}
	btn.Background(bg)
	if active {
		btn.ZIndex(2)
	}

	dur := "—"
	if !rec.Ended.IsZero() && !rec.Started.IsZero() && rec.Ended.After(rec.Started) {
		dur = rec.Ended.Sub(rec.Started).Round(time.Second).String()
	}

	btn.Children(func() {
		if active {
			ui.Box(c).
				Key("active-indicator").
				Absolute().
				Left(0).
				Top(0).
				Bottom(0).
				Width(s.Geometry.ActiveBarWidth).
				Background(s.Colors.Aqua).
				Transition(s.Motion.ActiveBarMatch("history-list"))
		}
		ui.Column(c).WidthPercent(100).Gap(s.Space(1)).Children(func() {
			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(s.Space(1.5)).Children(func() {
				ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Center).Gap(s.Space(1.5)).Children(func() {
					kit.StatusDot(c, s, outcomeTone(rec.Outcome))
					ui.Text(c, rec.Name).Font(s.FontSans).FontSize(12.5).FontWeight(600).TextColor(s.Colors.TextPrimary).SingleLine().Ellipsis("…")
					if entry.TaskDeleted {
						kit.Tag(c, s, T("已删除"), kit.ToneWarn, false)
					}
				})
				kit.Tag(c, s, T(string(rec.Outcome)), outcomeTone(rec.Outcome), false)
			})
			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ts := ""
				if !rec.Started.IsZero() {
					ts = rec.Started.Format("2006-01-02 15:04")
				}
				ui.Text(c, fmt.Sprintf("%s · %s", rec.Origin, ts)).Font(s.FontMono).FontFeatures("tnum").FontSize(11).TextColor(s.Colors.TextMuted)
				ui.Text(c, dur).Font(s.FontMono).FontFeatures("tnum").FontSize(11).TextColor(s.Colors.TextMuted)
			})
		})
	})
	if btn.Clicked() {
		onClick()
	}
}

func outcomeTone(o appcore.OutcomeState) kit.TagTone {
	switch o {
	case appcore.OutcomeRunning:
		return kit.ToneAqua
	case appcore.OutcomeSucceeded:
		return kit.ToneSuccess
	case appcore.OutcomeFailed:
		return kit.ToneDanger
	case appcore.OutcomeStopped:
		return kit.ToneWarn
	default:
		return kit.ToneNeutral
	}
}

func destStateTone(st syncengine.DestinationState) kit.TagTone {
	switch st {
	case syncengine.DestinationRunning:
		return kit.ToneAqua
	case syncengine.DestinationSucceeded:
		return kit.ToneSuccess
	case syncengine.DestinationFailed:
		return kit.ToneDanger
	case syncengine.DestinationIncomplete, syncengine.DestinationCanceled, syncengine.DestinationInterrupted:
		return kit.ToneWarn
	default:
		return kit.ToneNeutral
	}
}
