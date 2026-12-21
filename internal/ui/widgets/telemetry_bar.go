package widgets

import (
	"fmt"

	"syncmaid/internal/appcore"
	"syncmaid/internal/ui/kit"
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// TelemetryBar renders the docked active-run telemetry strip (Plate 02).
// Returns true if the user clicked Stop.
func TelemetryBar(c *ui.Context, s *theme.Spec, snap *appcore.LiveRunSnapshot, T func(string) string) bool {
	if snap == nil || !snap.Active {
		return false
	}
	stopClicked := false

	statusLabel := T("运行中")
	statusTone := kit.ToneAqua
	if snap.WaitingConfirm {
		statusLabel = T("等待删除确认")
		statusTone = kit.ToneDanger
	} else if snap.Stopping {
		statusLabel = T("正在停止")
		statusTone = kit.ToneWarn
	} else if snap.Stalled {
		statusLabel = T("传输停滞")
		statusTone = kit.ToneWarn
	}

	rateText := appcore.FormatRateHuman(snap.ByteRateBps)
	etaText := "—"
	if snap.HasETA {
		etaText = appcore.FormatETADuration(snap.ETA)
	}
	elapsedText := appcore.FormatElapsedMMSS(snap.Elapsed)
	metricsLine := fmt.Sprintf("%s · ETA %s · %s %s", rateText, etaText, T("已用"), elapsedText)

	ui.Column(c).
		WidthPercent(100).
		Padding(s.Space(2.5), s.Space(3.5)).
		Background(s.Colors.Surface).
		Border(s.Geometry.BorderWidth, s.Colors.BorderStrong).
		Radius(s.Geometry.RadiusMD).
		Gap(s.Space(2)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 2}, s.Colors.Aqua, 0)
		}).
		Children(func() {
			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(s.Space(2)).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(s.Space(2)).Grow(1).Basis(0).Children(func() {
					kit.Tag(c, s, statusLabel, statusTone, true)
					ui.Text(c, snap.TaskName).Font(s.FontSans).FontSize(13.5).Bold().TextColor(s.Colors.TextPrimary).SingleLine()
					destInfo := fmt.Sprintf("%s %d/%d · %s", T("目标"), snap.CurrentDestIndex, snap.TotalDests, snap.CurrentDestName)
					ui.Text(c, destInfo).Font(s.FontMono).FontSize(11).TextColor(s.Colors.TextMuted).SingleLine().Ellipsis("…")
				})
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(s.Space(2.5)).Children(func() {
					ui.Text(c, metricsLine).
						Font(s.FontMono).
						FontFeatures("tnum").
						FontSize(11.5).
						FontWeight(600).
						TextColor(s.Colors.TextPrimary).
						SingleLine()
					if kit.Button(c, s, T("停止"), kit.BtnDangerOutline, kit.ButtonOpts{Small: true, Disabled: snap.Stopping}).Clicked() {
						stopClicked = true
					}
				})
			})

			kit.RazorProgress(c, s, snap.Fraction, snap.WaitingConfirm)

			ui.Row(c).WidthPercent(100).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(s.Space(2)).Children(func() {
				path := snap.CurrentPath
				if path == "" {
					path = T(snap.Stage)
				}
				ui.Text(c, path).
					Font(s.FontMono).
					FontSize(11).
					TextColor(s.Colors.TextSecondary).
					SingleLine().
					TruncateMiddle().
					Grow(1).
					Basis(0)
				pr := snap.Progress
				counts := ""
				if rm := pr.PlannedRemoveFiles + pr.PlannedRemoveDirs; rm > 0 && (pr.Stage == "移除多余文件" || pr.Stage == "清理多余空目录") {
					// Cleanup phase: count what the bar is measuring, not the finished copy pass.
					counts = fmt.Sprintf("%s %d / %d", T(pr.Stage), pr.Removed+pr.RemovedDirs, rm)
				} else if pr.Total > 0 {
					counts = fmt.Sprintf("%d / %d %s", appcore.DestinationDoneFiles(pr), pr.Total, T("文件"))
				}
				if counts != "" {
					ui.Text(c, counts).Font(s.FontMono).FontFeatures("tnum").FontSize(11).TextColor(s.Colors.TextMuted).SingleLine()
				}
			})
		})

	return stopClicked
}
