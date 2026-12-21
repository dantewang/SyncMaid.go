package views

import (
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/state"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// RenderApp renders the entire SyncMaid window: custom Swiss titlebar, left rail,
// active view plate, toast banner, and modal overlay host.
func RenderApp(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	c.SetTheme(s.ToMyGoTheme())

	ui.Column(c).
		WidthPercent(100).
		HeightPercent(100).
		Background(s.Colors.Canvas).
		Children(func() {
			renderTitleBar(c, s, st, act)

			ui.Row(c).
				WidthPercent(100).
				Grow(1).
				Basis(0).
				Children(func() {
					renderNavRail(c, s, st, act)
					renderMainContent(c, s, st, act)
				})
		})

	if st.Toast != nil {
		ui.Overlay(c, func() {
			tone := kit.ToneSuccess
			if st.Toast.IsError {
				tone = kit.ToneDanger
			} else if st.Toast.IsWarn {
				tone = kit.ToneWarn
			}
			toast := kit.ToastBanner(c, s, tone, st.Toast.Message).
				Key("toast-banner").
				Absolute().
				Right(s.Space(4)).
				Bottom(s.Space(4))
			if toast.Clicked() && act.OnDismissToast != nil {
				act.OnDismissToast()
			}
		})
	}

	renderModalHost(c, s, st, act)
}

func renderTitleBar(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	ui.Row(c).
		WidthPercent(100).
		Height(s.Geometry.TitleBarH).
		Padding(0, 0, 0, s.Space(3)).
		Background(s.Colors.Surface).
		BorderWidth(0, 0, s.Geometry.BorderWidth, 0).
		BorderColor(s.Colors.BorderHairline).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Children(func() {
			// Draggable left brand strip
			ui.Row(c).
				Grow(1).
				Basis(0).
				Height(s.Geometry.TitleBarH).
				AlignItems(ui.Center).
				Gap(s.Space(2.5)).
				DragWindow().
				Children(func() {
					ui.Box(c).
						Size(14, 14).
						Background(s.Colors.Aqua).
						Border(s.Geometry.BorderWidth, s.Colors.BrandPrimary).
						Radius(s.Geometry.RadiusSM)
					ui.Text(c, "SyncMaid").
						Font(s.FontSans).
						FontSize(12.5).
						Bold().
						TextColor(s.Colors.TextPrimary).
						SingleLine()
					if st.AppVersion != "" {
						kit.Tag(c, s, st.AppVersion, kit.ToneNeutral, false)
					}
					if st.IsLiveRunning() {
						kit.Tag(c, s, act.tr("运行中"), kit.ToneAqua, true)
					}
				})

			// Right controls + Windows caption buttons
			ui.Row(c).
				Shrink(0).
				Height(s.Geometry.TitleBarH).
				AlignItems(ui.Center).
				Gap(s.Space(2)).
				Children(func() {
					autoServing := st.AutoTriggers == state.AutoServing
					autoLabel := act.tr("自动触发：运行中")
					if !autoServing {
						autoLabel = act.tr("自动触发：已暂停")
					}
					if kit.Switch(c, s, &autoServing, autoLabel).Changed() && act.OnToggleAutoTrigger != nil {
						act.OnToggleAutoTrigger(!autoServing)
					}

					taskCount := 0
					if st.Library != nil {
						taskCount = len(st.Library.Tasks)
					}
					if kit.Button(c, s, act.tr("全部运行"), kit.BtnPrimary, kit.ButtonOpts{
						Small:    true,
						Disabled: taskCount == 0 || st.IsLiveRunning() || st.LoadErr != nil,
					}).Clicked() && act.OnRunAll != nil {
						act.OnRunAll()
					}

					// Caption buttons
					ui.Row(c).Height(s.Geometry.TitleBarH).Margin(0, 0, 0, s.Space(1)).Children(func() {
						if captionBtn(c, s, "—", "Minimize", false).Clicked() && act.OnMinimize != nil {
							act.OnMinimize()
						}
						if captionBtn(c, s, "□", "Maximize", false).Clicked() && act.OnMaximize != nil {
							act.OnMaximize()
						}
						if captionBtn(c, s, "✕", "Close", true).Clicked() && act.OnClose != nil {
							act.OnClose()
						}
					})
				})
		})
}

func captionBtn(c *ui.Context, s *theme.Spec, glyph, label string, isClose bool) ui.Element {
	btn := ui.ButtonBase(c).
		Width(38).
		Height(s.Geometry.TitleBarH - 1).
		Cursor(ui.CursorPointer).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Label(label)
	fg := s.Colors.TextSecondary
	if btn.Hovered() {
		if isClose {
			btn.Background(s.Colors.Danger)
			fg = ui.Hex("#FFFFFF")
		} else {
			btn.Background(s.Colors.Subtle)
			fg = s.Colors.TextPrimary
		}
	}
	return btn.Children(func() {
		ui.Text(c, glyph).Font(s.FontMono).FontSize(11).TextColor(fg)
	})
}

func renderNavRail(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	ui.Column(c).
		Width(s.Geometry.RailWidth).
		HeightPercent(100).
		Padding(s.Space(2), s.Space(1)).
		Background(s.Colors.Subtle).
		BorderWidth(0, s.Geometry.BorderWidth, 0, 0).
		BorderColor(s.Colors.BorderHairline).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Children(func() {
			topZ := 2
			bottomZ := 1
			if st.ActiveNav == state.NavSettings {
				topZ = 1
				bottomZ = 2
			}
			ui.Column(c).Key("rail-top-group").ZIndex(topZ).AlignItems(ui.Center).Gap(s.Space(1)).Children(func() {
				if kit.RailItem(c, s, "▣", act.tr("任务"), st.ActiveNav == state.NavTasks).Clicked() && act.OnNavigate != nil {
					act.OnNavigate(state.NavTasks)
				}
				if kit.RailItem(c, s, "≡", act.tr("记录"), st.ActiveNav == state.NavHistory).Clicked() && act.OnNavigate != nil {
					act.OnNavigate(state.NavHistory)
				}
				if kit.RailItem(c, s, "⇄", act.tr("拓扑"), st.ActiveNav == state.NavTopology).Clicked() && act.OnNavigate != nil {
					act.OnNavigate(state.NavTopology)
				}
			})
			ui.Column(c).Key("rail-bottom-group").ZIndex(bottomZ).AlignItems(ui.Center).Gap(s.Space(1)).Children(func() {
				if kit.RailItem(c, s, "⚙", act.tr("设置"), st.ActiveNav == state.NavSettings).Clicked() && act.OnNavigate != nil {
					act.OnNavigate(state.NavSettings)
				}
			})
		})
}

func renderMainContent(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	ui.Column(c).
		Grow(1).
		Basis(0).
		HeightPercent(100).
		Children(func() {
			if st.LoadErr != nil {
				renderLoadErrorBanner(c, s, st, act)
			}
			viewKey := "view-tasks"
			switch st.ActiveNav {
			case state.NavHistory:
				viewKey = "view-history"
			case state.NavTopology:
				viewKey = "view-topology"
			case state.NavSettings:
				viewKey = "view-settings"
			}
			ui.Column(c).
				Key("view-stage").
				WidthPercent(100).
				Grow(1).
				Basis(0).
				Clip().
				Children(func() {
					ui.Column(c).
						Key(viewKey).
						WidthPercent(100).
						Grow(1).
						Basis(0).
						Transition(s.Motion.ViewCrossfade).
						Children(func() {
							switch st.ActiveNav {
							case state.NavTasks:
								renderWorkbenchView(c, s, st, act)
							case state.NavHistory:
								renderHistoryView(c, s, st, act)
							case state.NavTopology:
								renderTopologyView(c, s, st, act)
							case state.NavSettings:
								renderSettingsView(c, s, st, act)
							}
						})
				})
		})
}

func renderLoadErrorBanner(c *ui.Context, s *theme.Spec, st *state.AppState, act Actions) {
	ui.Row(c).WidthPercent(100).Padding(s.Space(2.5), s.Space(4), 0, s.Space(4)).Children(func() {
		kit.Strip(c, s, kit.ToneDanger, func() {
			ui.Text(c, act.tr("tasks-go.json 读取或校验失败，已禁止写入空配置覆盖原文件。")).
				Font(s.FontSans).
				FontSize(12).
				Bold().
				TextColor(s.Colors.Danger)
			if st.LoadErr.Primary.Err != nil {
				ui.Text(c, st.LoadErr.Primary.Err.Error()).
					Font(s.FontMono).
					FontSize(11).
					TextColor(s.Colors.TextSecondary).
					SingleLine().
					TruncateMiddle()
			}
		}, func() {
			if st.LoadErr.CanRecover() && kit.Button(c, s, act.tr("从 .bak 恢复…"), kit.BtnDanger, kit.ButtonOpts{Small: true}).Clicked() && act.OnRecoverBackup != nil {
				act.OnRecoverBackup()
			}
			if kit.Button(c, s, act.tr("打开 Data 目录"), kit.BtnSecondary, kit.ButtonOpts{Small: true}).Clicked() && act.OnOpenDataDir != nil {
				act.OnOpenDataDir()
			}
		})
	})
}
