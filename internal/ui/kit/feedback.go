package kit

import (
	"syncmaid/internal/ui/theme"

	"github.com/egoist/mygo/ui"
)

// TagTone determines the semantic color pair of a Tag.
type TagTone uint8

const (
	ToneNeutral TagTone = iota
	ToneAqua
	ToneMove
	ToneDanger
	ToneWarn
	ToneSuccess
)

// StatusDot renders a compact colored circular/square indicator matching the active GeometrySpec.
func StatusDot(c *ui.Context, s *theme.Spec, tone TagTone) ui.Element {
	col := s.Colors.BorderStrong
	switch tone {
	case ToneAqua:
		col = s.Colors.Aqua
	case ToneMove:
		col = s.Colors.MoveAccent
	case ToneDanger:
		col = s.Colors.Danger
	case ToneWarn:
		col = s.Colors.Warning
	case ToneSuccess:
		col = s.Colors.Success
	}
	return ui.Box(c).
		Size(7, 7).
		Background(col).
		Radius(s.Geometry.RadiusPill).
		Shrink(0)
}

// Tag renders a crisp uppercase or status micro-badge.
func Tag(c *ui.Context, s *theme.Spec, text string, tone TagTone, withDot bool) ui.Element {
	bg, border, fg := toneColors(s, tone)
	return ui.Row(c).
		Height(20).
		Padding(0, s.Space(1.75)).
		Background(bg).
		Border(s.Geometry.BorderWidth, border).
		Radius(s.Geometry.RadiusSM).
		AlignItems(ui.Center).
		Gap(s.Space(1.25)).
		Shrink(0).
		Children(func() {
			if withDot {
				StatusDot(c, s, tone)
			}
			ui.Text(c, text).
				Font(s.FontMono).
				FontSize(10.5).
				FontWeight(600).
				TextColor(fg).
				SingleLine()
		})
}

func toneColors(s *theme.Spec, tone TagTone) (bg, border, fg ui.Color) {
	c := s.Colors
	switch tone {
	case ToneAqua:
		return c.AquaSoft, c.Aqua, c.AquaInk
	case ToneMove:
		return c.MoveSoft, c.MoveBorder, c.MoveAccent
	case ToneDanger:
		return c.DangerSoft, c.DangerBorder, c.Danger
	case ToneWarn:
		return c.WarningSoft, c.WarningBorder, c.Warning
	case ToneSuccess:
		return c.SuccessSoft, c.SuccessBorder, c.Success
	default:
		return c.Subtle, c.BorderHairline, c.TextSecondary
	}
}

func indeterminateBarSpan(trackX, trackW, phase float32) (x, w float32) {
	if trackW <= 0 {
		return trackX, 0
	}
	rawW := trackW * 0.34
	rawX := trackX - rawW + (trackW+rawW)*phase
	left := max(rawX, trackX)
	right := min(rawX+rawW, trackX+trackW)
	return left, max(0, right-left)
}

// RazorProgress renders a 4px precision progress bar.
// fraction in [0, 1] renders determinate progress; fraction < 0 renders an indeterminate sweep.
func RazorProgress(c *ui.Context, s *theme.Spec, fraction float64, danger bool) ui.Element {
	fillCol := s.Colors.Aqua
	if danger {
		fillCol = s.Colors.Danger
	}
	track := ui.Row(c).
		WidthPercent(100).
		Height(4).
		Background(s.Colors.Subtle).
		Radius(s.Geometry.RadiusPill).
		Clip()

	if fraction < 0 {
		track.Draw(func(p *ui.Painter, r ui.Rect) {
			p.AnimationFrame()
			phase := float32((c.Now().UnixMilli() % 1400)) / 1400.0
			x, w := indeterminateBarSpan(r.X, r.W, phase)
			if w > 0 {
				p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, fillCol, s.Geometry.RadiusPill)
			}
		})
		return track
	}
	if fraction > 1 {
		fraction = 1
	}
	track.Children(func() {
		ui.Box(c).
			WidthPercent(float32(fraction * 100)).
			Height(4).
			Background(fillCol).
			Radius(s.Geometry.RadiusPill)
	})
	return track
}

// Strip renders an inline feedback or blocking banner with a 3px left accent bar.
func Strip(c *ui.Context, s *theme.Spec, tone TagTone, content func(), action func()) ui.Element {
	bg, border, accent := toneColors(s, tone)
	if tone == ToneAqua {
		accent = s.Colors.BrandPrimary
	}
	return ui.Row(c).
		WidthPercent(100).
		Padding(s.Space(2.25), s.Space(3)).
		Background(bg).
		BorderWidth(s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.ActiveBarWidth).
		BorderColor(border).
		Radius(s.Geometry.RadiusMD).
		AlignItems(ui.Center).
		Justify(ui.SpaceBetween).
		Gap(s.Space(2.5)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: s.Geometry.ActiveBarWidth, H: r.H}, accent, 0)
		}).
		Children(func() {
			ui.Column(c).Grow(1).Basis(0).Gap(s.Space(0.75)).Children(content)
			if action != nil {
				ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(s.Space(2)).Children(action)
			}
		})
}

// ToastBanner renders a high-contrast Swiss inverse notification pill.
// Clicking it reports Clicked() so callers can dismiss it.
func ToastBanner(c *ui.Context, s *theme.Spec, tone TagTone, message string) ui.Element {
	el := ui.ButtonBase(c).
		Cursor(ui.CursorPointer).
		Label(message).
		Padding(s.Space(2), s.Space(3)).
		Background(s.Colors.Inverse).
		Radius(s.Geometry.RadiusMD).
		AlignItems(ui.Center).
		Gap(s.Space(2)).
		Transition(s.Motion.OverlayFade)
	if s.Geometry.UseShadows {
		el.Shadow(0, 8, 24, -4, s.Colors.Shadow)
	} else {
		el.Border(s.Geometry.BorderWidth, s.Colors.BorderStrong)
	}
	return el.Children(func() {
		StatusDot(c, s, tone)
		ui.Text(c, message).
			Font(s.FontSans).
			FontSize(12).
			TextColor(s.Colors.TextInverse).
			SingleLine()
	})
}

// HelpPopover renders a 15x15 "?" trigger button that reveals an on-demand Swiss popover.
func HelpPopover(c *ui.Context, s *theme.Spec, key any, title string, body string) ui.Element {
	type helpState struct {
		open bool
	}
	var anchorEl ui.Element
	anchorEl = ui.ButtonBase(c).
		Size(15, 15).
		Radius(s.Geometry.RadiusPill).
		Border(s.Geometry.BorderWidth, s.Colors.BorderStrong).
		Background(s.Colors.Surface).
		Cursor(ui.CursorPointer).
		AlignItems(ui.Center).
		Justify(ui.Center).
		Transition(s.Motion.ColorHover).
		Label("? " + title)

	st := ui.Local(anchorEl, key, func() helpState { return helpState{} })
	if anchorEl.Clicked() {
		st.open = !st.open
	}
	fg := s.Colors.TextMuted
	if st.open || anchorEl.Hovered() {
		anchorEl.Background(s.Colors.AquaSoft).BorderColor(s.Colors.BrandPrimary)
		fg = s.Colors.BrandPrimary
	}
	anchorEl.Children(func() {
		ui.Text(c, "?").Font(s.FontMono).FontSize(10).Bold().TextColor(fg)
	})

	ui.PopoverBase(c, anchorEl, &st.open, func(panel ui.Element) {
		panel.
			Key("help-popover").
			Width(268).
			Margin(s.Space(1.5), 0, 0, 0).
			Padding(s.Space(2.5), s.Space(3)).
			Background(s.Colors.Surface).
			BorderWidth(s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.BorderWidth, s.Geometry.ActiveBarWidth).
			BorderColor(s.Colors.BorderStrong).
			Radius(s.Geometry.RadiusMD).
			Transition(s.Motion.PopoverFade).
			Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: s.Geometry.ActiveBarWidth, H: r.H}, s.Colors.Aqua, 0)
			})
		if s.Geometry.UseShadows {
			panel.Shadow(0, 8, 24, -4, s.Colors.Shadow)
		}
		panel.Children(func() {
			ui.Column(c).Gap(s.Space(1)).Children(func() {
				if title != "" {
					ui.Text(c, title).
						Font(s.FontSans).
						FontSize(11.5).
						Bold().
						TextColor(s.Colors.TextPrimary)
				}
				ui.Text(c, body).
					Font(s.FontSans).
					FontSize(11.5).
					LineHeight(1.45).
					TextColor(s.Colors.TextSecondary)
			})
		})
	})
	return anchorEl
}
