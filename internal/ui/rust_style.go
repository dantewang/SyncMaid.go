package ui

import (
	"github.com/egoist/mygo/ui"
)

// Marathon Light-Chassis tokens anchored on Electric Blue (#00D4FF) and Pitch-Black (#060708).
func rgb(v uint32) ui.Color {
	return ui.Color{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}
}

var (
	marathonBlack         = rgb(0x060708)
	marathonBlack2        = rgb(0x0F1116)
	marathonBlackLine     = rgb(0x1E222B)
	marathonDarkCtrl      = rgb(0x171A21)
	marathonDarkHover     = rgb(0x222630)
	marathonDarkMuted     = rgb(0x8A93A0)
	marathonWhite         = rgb(0xFFFFFF)
	marathonSoft          = rgb(0xF4F5F2)
	marathonLightCtrl     = rgb(0xECEEE8)
	marathonLightHover    = rgb(0xDFE2DA)
	marathonHairline      = rgb(0xECEEE8)
	marathonAccent        = rgb(0x00D4FF)
	marathonAccentHover   = rgb(0x33DFFF)
	marathonAccentPressed = rgb(0x00B4DB)
	marathonAccentTint    = rgb(0xE6FAFF)
	marathonMirror        = rgb(0xFF1E6E)
	marathonInterceptTint = rgb(0xFFF0F5)

	ribbonRailBg      = marathonBlack
	ribbonSidebarBg   = marathonWhite
	ribbonSurfaceCard = marathonWhite
	ribbonBlue        = rgb(0x0077FF)
	ribbonBlueHover   = rgb(0x1D8BFF)
	ribbonBluePressed = rgb(0x005FCC)
	ribbonBlueSoft    = marathonAccentTint
	ribbonSuccess     = rgb(0x16A34A)
	ribbonMove        = rgb(0xFF5C00)
	ribbonWarnSoft    = rgb(0xFFF7E6)
)

var porcelain = func() ui.Theme {
	t := ui.LightTheme()
	t.Background = marathonWhite
	t.Surface = ribbonSurfaceCard
	t.SurfaceHover = marathonLightCtrl
	t.SurfacePressed = marathonLightHover
	t.Text = marathonBlack
	t.TextMuted = rgb(0x525A66)
	t.Border = rgb(0xCFD3CB)
	t.Accent = marathonAccent
	t.InactiveAccent = marathonAccent
	t.AccentText = marathonBlack
	t.AccentHover = marathonAccentHover
	t.AccentPressed = marathonAccentPressed
	t.Danger = marathonMirror
	t.Warning = rgb(0xD97706)
	t.Success = ribbonSuccess
	t.Focus = marathonAccent
	t.Selection = marathonAccentTint
	t.FontSize = 15
	t.Radius = 0
	t.Spacing = 4
	return *t
}()

func paintRibbonStripe(e ui.Element) ui.Element {
	return e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 5, H: r.H}, marathonAccent, 0)
	})
}

func canHover(e ui.Element) bool {
	return !e.IsDisabled() && e.Hovered()
}

func paintButtonSurface(p *ui.Painter, r ui.Rect, bg, border ui.Color, borderW float32) {
	if bg.A > 0 {
		p.Fill(r, bg, 0)
	}
	if borderW > 0 && border.A > 0 {
		half := borderW / 2
		p.Stroke(ui.Rect{X: r.X + half, Y: r.Y + half, W: r.W - borderW, H: r.H - borderW}, border, 0, borderW)
	}
}

func porcelainChoice(c *ui.Context, glyph, title, body string, selected, disabled bool, choose func()) ui.Element {
	e := ui.ButtonBase(c).Label(title).FillWidth().Justify(ui.Start).Gap(10).Padding(10, 14, 10, 16).MinHeight(58).Disabled(disabled)
	bg, border := porcelain.Surface, porcelain.Border
	if selected {
		bg, border = marathonAccentTint, marathonBlack
	} else if e.Pressed() {
		bg = porcelain.SurfacePressed
	} else if canHover(e) {
		bg, border = marathonSoft, marathonBlack
	}
	e = e.Border(1, border).Background(bg)
	if selected {
		e = e.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 4, H: r.H}, marathonAccent, 0)
		})
	}
	return e.Children(func() {
		radio := ui.Column(c).Size(14, 14).AlignItems(ui.Center).Justify(ui.Center).Shrink(0)
		if selected {
			radio.Border(1.5, marathonBlack).Background(marathonAccent).Children(func() {
				ui.Box(c).Size(6, 6).Background(marathonBlack)
			})
		} else {
			radio.Border(1.5, porcelain.Border).Background(marathonWhite)
		}
		ui.Icon(c, porcelainGlyphs[glyph]).Size(18, 18).Shrink(0)
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(14).FontWeight(700)
			ui.Text(c, body).FontSize(12).TextColor(porcelain.TextMuted)
		})
	}).OnClick(choose)
}

func porcelainButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Padding(5, 10).Border(1, ui.Transparent).TextColor(porcelain.Text).Children(func() {
		ui.Text(c, text).FontSize(14)
	})
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		bg, border := porcelain.Surface, porcelain.Border
		if b.Pressed() {
			bg = porcelain.SurfacePressed
		} else if canHover(b) {
			bg, border = porcelain.SurfaceHover, marathonBlack
		}
		paintButtonSurface(p, r, bg, border, 1)
	})
}

func ribbonInkButton(c *ui.Context, text string, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Padding(6, 13).Disabled(disabled)
	bg, fg := marathonBlack, marathonWhite
	if b.Pressed() {
		bg, fg = marathonAccentPressed, marathonBlack
	} else if canHover(b) {
		bg, fg = marathonAccent, marathonBlack
	}
	return b.Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(fg)
	})
}

func porcelainCompactButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(26).Padding(0, 9).Border(1, ui.Transparent).TextColor(porcelain.Text).Children(func() {
		ui.Text(c, text).FontSize(12).FontWeight(600)
	})
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		bg, border := porcelain.Surface, porcelain.Border
		if b.Pressed() {
			bg = porcelain.SurfacePressed
		} else if canHover(b) {
			bg, border = porcelain.SurfaceHover, marathonBlack
		}
		paintButtonSurface(p, r, bg, border, 1)
	})
}

func ribbonDangerButton(c *ui.Context, text string, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Padding(5, 12).Disabled(disabled)
	bg, border, fg := marathonInterceptTint, porcelain.Danger, porcelain.Danger
	if b.Pressed() {
		bg, border, fg = rgb(0xC91454), rgb(0xC91454), marathonWhite
	} else if canHover(b) {
		bg, border, fg = porcelain.Danger, porcelain.Danger, marathonWhite
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(fg)
	})
}

func marathonCompactDangerButton(c *ui.Context, text string, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(26).Padding(0, 9).Disabled(disabled)
	bg, border, fg := marathonInterceptTint, porcelain.Danger, porcelain.Danger
	if b.Pressed() {
		bg, border, fg = rgb(0xC91454), rgb(0xC91454), marathonWhite
	} else if canHover(b) {
		bg, border, fg = porcelain.Danger, porcelain.Danger, marathonWhite
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(12).FontWeight(700).TextColor(fg)
	})
}

func marathonSolidDangerButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(28).Padding(0, 12).TextColor(marathonWhite).Children(func() {
		ui.Text(c, text).Font("Consolas").FontSize(12).FontWeight(700).TextColor(marathonWhite)
	})
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := marathonMirror
		if b.Pressed() {
			bg = rgb(0xC91454)
		} else if canHover(b) {
			bg = rgb(0xFF4285)
		}
		paintButtonSurface(p, r, bg, ui.Transparent, 0)
	})
}

// marathonSegmentedTrack wraps multi-choice options in a single recessed #ECEEE8 track.
func marathonSegmentedTrack(c *ui.Context, body func()) ui.Element {
	return ui.Row(c).Background(marathonLightCtrl).Border(1, porcelain.Border).Padding(2).Gap(2).AlignItems(ui.Center).Children(body)
}

func segmentItem(c *ui.Context, text string, selected, disabled bool, height float32, padH, fontSize float32, glyph ...string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Selected(selected).Radius(0).Height(height).Padding(0, padH).Gap(5).Disabled(disabled)
	bg, fg := ui.Transparent, porcelain.TextMuted
	weight := 600
	if selected {
		bg, fg = marathonWhite, marathonBlack
		weight = 700
	} else if b.Pressed() {
		bg, fg = marathonLightHover, marathonBlack
	} else if canHover(b) {
		bg, fg = ui.Color{R: 255, G: 255, B: 255, A: 150}, marathonBlack
	}
	el := b.Background(bg).TextColor(fg).Children(func() {
		if len(glyph) > 0 && porcelainGlyphs[glyph[0]] != nil {
			ui.Icon(c, porcelainGlyphs[glyph[0]]).Size(14, 14)
		}
		ui.Text(c, text).FontSize(fontSize).FontWeight(weight).TextColor(fg)
	})
	if selected {
		el = el.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 3, W: r.W, H: 3}, marathonAccent, 0)
		})
	}
	return el
}

func porcelainSegment(c *ui.Context, text string, selected, disabled bool, glyph ...string) ui.Element {
	return segmentItem(c, text, selected, disabled, 30, 11, 13, glyph...)
}

func porcelainCompactSegment(c *ui.Context, text string, selected, disabled bool) ui.Element {
	return segmentItem(c, text, selected, disabled, 24, 8, 12)
}

func marathonBadge(c *ui.Context, text string, bg, fg ui.Color) ui.Element {
	return ui.Box(c).Background(bg).Padding(2, 7).Shrink(0).Children(func() {
		ui.Text(c, text).Font("Consolas").FontSize(11).FontWeight(700).TextColor(fg).SingleLine()
	})
}

func marathonIndicatorDot(c *ui.Context, on bool, offBorder, onFill, onBorder ui.Color) {
	dot := ui.Box(c).Size(8, 8).Shrink(0)
	if on {
		dot = dot.Background(onFill)
		if onBorder.A > 0 {
			dot = dot.Border(1, onBorder)
		}
	} else {
		dot = dot.Background(ui.Transparent).Border(1.5, offBorder)
	}
}

func marathonDarkButton(c *ui.Context, text string, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(30).Padding(0, 12).Disabled(disabled)
	bg, border, fg := marathonDarkCtrl, marathonBlackLine, marathonWhite
	weight := 600
	if b.Pressed() {
		bg, border, fg = marathonAccentPressed, marathonAccentPressed, marathonBlack
		weight = 700
	} else if canHover(b) {
		bg, border, fg = marathonAccent, marathonAccent, marathonBlack
		weight = 700
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(12).FontWeight(weight).TextColor(fg)
	})
}

func marathonDarkIconButton(c *ui.Context, glyphText, label string, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Padding(0).Radius(0).Size(28, 28).Label(label).Tooltip(label).Shrink(0).Disabled(disabled)
	bg, border, fg := marathonDarkCtrl, marathonBlackLine, marathonWhite
	if b.Pressed() {
		bg, border, fg = marathonAccentPressed, marathonAccentPressed, marathonBlack
	} else if canHover(b) {
		bg, border, fg = marathonAccent, marathonAccent, marathonBlack
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, glyphText).Font("Consolas").FontSize(16).FontWeight(700).TextColor(fg)
	})
}

func marathonAccentButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(30).Padding(0, 12).Border(1, ui.Transparent).TextColor(marathonBlack).Children(func() {
		ui.Text(c, text).FontSize(12).FontWeight(700).TextColor(marathonBlack)
	})
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := marathonWhite
		border := ui.Color{R: 6, G: 7, B: 8, A: 72}
		if b.Pressed() {
			bg, border = marathonLightCtrl, marathonBlack
		} else if canHover(b) {
			bg, border = marathonSoft, marathonBlack
		}
		paintButtonSurface(p, r, bg, border, 1)
	})
}

func marathonAccentToggle(c *ui.Context, text string, active bool) ui.Element {
	var borderW float32 = 1
	weight := 600
	if active {
		borderW, weight = 1.5, 700
	}
	b := ui.ButtonBase(c).Label(text).Selected(active).Radius(0).Height(30).Padding(0, 10).Gap(7).Border(borderW, ui.Transparent).TextColor(marathonBlack).Children(func() {
		marathonIndicatorDot(c, active, marathonBlack, marathonAccent, marathonBlack)
		ui.Text(c, text).FontSize(12).FontWeight(weight).TextColor(marathonBlack)
	})
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		bg := marathonWhite
		border := ui.Color{R: 6, G: 7, B: 8, A: 82}
		if active {
			border = marathonBlack
		}
		if b.Pressed() {
			bg, border = marathonLightCtrl, marathonBlack
		} else if canHover(b) {
			bg, border = marathonSoft, marathonBlack
		}
		paintButtonSurface(p, r, bg, border, borderW)
	})
}

func marathonDarkToggle(c *ui.Context, text string, active, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Label(text).Selected(active).Radius(0).Height(30).Padding(0, 10).Gap(7).Disabled(disabled)
	bg, border, fg := marathonBlack2, marathonBlackLine, marathonDarkMuted
	weight := 600
	if active {
		bg, border, fg = marathonAccent, marathonAccent, marathonBlack
		weight = 700
		if canHover(b) {
			bg, border = marathonAccentHover, marathonAccentHover
		} else if b.Pressed() {
			bg, border = marathonAccentPressed, marathonAccentPressed
		}
	} else if b.Pressed() {
		bg, border, fg = marathonDarkCtrl, marathonAccent, marathonWhite
	} else if canHover(b) {
		bg, border, fg = marathonDarkHover, marathonAccent, marathonWhite
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		marathonIndicatorDot(c, active, fg, marathonBlack, ui.Transparent)
		ui.Text(c, text).FontSize(12).FontWeight(weight).TextColor(fg)
	})
}

func marathonLightToggle(c *ui.Context, text string, active, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Label(text).Selected(active).Radius(0).Height(28).Padding(0, 9).Gap(6).Disabled(disabled)
	bg, border, fg := marathonSoft, porcelain.Border, porcelain.TextMuted
	weight := 600
	if active {
		bg, border, fg = marathonAccentTint, marathonBlack, marathonBlack
		weight = 700
	} else if b.Pressed() {
		bg, border, fg = marathonLightHover, marathonBlack, marathonBlack
	} else if canHover(b) {
		bg, border, fg = marathonLightCtrl, marathonBlack, marathonBlack
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		marathonIndicatorDot(c, active, fg, marathonAccent, marathonBlack)
		ui.Text(c, text).FontSize(12).FontWeight(weight).TextColor(fg)
	})
}

func marathonDangerToggle(c *ui.Context, text string, active, disabled bool) ui.Element {
	b := ui.ButtonBase(c).Label(text).Selected(active).Radius(0).Height(26).Padding(0, 8).Gap(6).Disabled(disabled)
	bg, border, fg := marathonSoft, porcelain.Border, porcelain.TextMuted
	weight := 600
	if active {
		bg, border, fg = marathonInterceptTint, marathonMirror, marathonMirror
		weight = 700
	} else if b.Pressed() {
		bg, border, fg = marathonLightHover, marathonBlack, marathonBlack
	} else if canHover(b) {
		bg, border, fg = marathonLightCtrl, marathonBlack, marathonBlack
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		marathonIndicatorDot(c, active, fg, marathonMirror, marathonMirror)
		ui.Text(c, text).FontSize(12).FontWeight(weight).TextColor(fg)
	})
}

func marathonProgressBar(c *ui.Context, fraction float64, trackBg, fillBg, borderColor ui.Color, height float32) ui.Element {
	box := ui.Box(c).Height(height).Background(trackBg)
	if borderColor.A > 0 {
		box = box.Border(1, borderColor)
	}
	return box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		f := fraction
		if f < 0 {
			f = 0.25
		}
		if f > 1 {
			f = 1
		}
		w := r.W * float32(f)
		if w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, fillBg, 0)
		}
	})
}

// marathonDarkNotchCard renders a borderless White NotchCard intended for Pitch-Black (#060708) backdrops.
func marathonDarkNotchCard(c *ui.Context, body func(), footLeft func(), ctaLabel string, ctaDanger, ctaDisabled bool, ctaHeight float32, onCTA func()) ui.Element {
	if ctaHeight <= 0 {
		ctaHeight = 48
	}
	return ui.Column(c).FillWidth().Gap(0).Children(func() {
		ui.Column(c).FillWidth().Background(marathonWhite).Padding(18, 22, 12, 22).Gap(10).Children(body)
		if footLeft == nil && ctaLabel == "" {
			return
		}
		ui.Row(c).FillWidth().MinHeight(ctaHeight).AlignItems(ui.Stretch).Gap(0).Children(func() {
			ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Wrap().Background(marathonWhite).Padding(9, 14, 9, 22).AlignItems(ui.Center).Gap(8).Children(func() {
				if footLeft != nil {
					footLeft()
				}
			})
			if ctaLabel != "" {
				ui.Column(c).Shrink(0).Background(marathonWhite).Gap(0).Children(func() {
					ui.Box(c).Grow(1).FillWidth().Background(marathonWhite)
					btn := ui.ButtonBase(c).Label(ctaLabel).Radius(0).MinWidth(156).Height(ctaHeight).Padding(0, 22).Disabled(ctaDisabled)
					bg, fg, border := marathonBlack, marathonWhite, marathonBlack
					if ctaDanger {
						fg = marathonMirror
						if canHover(btn) || btn.Pressed() {
							border = marathonWhite
						}
					} else if canHover(btn) || btn.Pressed() {
						fg = marathonAccent
						border = marathonWhite
					}
					btn.Border(3, border).Background(bg).TextColor(fg).Children(func() {
						ui.Text(c, ctaLabel).Font("Consolas").FontSize(14).FontWeight(700).TextColor(fg)
					}).OnClick(onCTA)
				})
			}
		})
	})
}

// marathonAccentNotchCard renders an Electric Blue (#00D4FF) NotchCard intended for White (#FFFFFF) stages.
func marathonAccentNotchCard(c *ui.Context, body func(), footLeft func(), ctaLabel string, ctaDanger, ctaDisabled bool, onCTA func()) ui.Element {
	return ui.Column(c).FillWidth().Gap(0).Children(func() {
		ui.Column(c).FillWidth().Background(marathonAccent).Padding(18, 22, 12, 22).Gap(8).Children(body)
		ui.Row(c).FillWidth().MinHeight(48).AlignItems(ui.Stretch).Gap(0).Children(func() {
			ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Wrap().Background(marathonAccent).Padding(9, 14, 9, 22).AlignItems(ui.Center).Gap(8).Children(func() {
				if footLeft != nil {
					footLeft()
				}
			})
			if ctaLabel != "" {
				ui.Column(c).Shrink(0).Background(marathonAccent).Gap(0).Children(func() {
					ui.Box(c).Grow(1).FillWidth().Background(marathonAccent)
					btn := ui.ButtonBase(c).Label(ctaLabel).Radius(0).MinWidth(148).Height(48).Padding(0, 20).Disabled(ctaDisabled)
					bg, fg, border := marathonWhite, marathonBlack, marathonWhite
					if ctaDanger {
						fg = marathonMirror
						if canHover(btn) || btn.Pressed() {
							border = marathonAccent
						}
					} else if canHover(btn) || btn.Pressed() {
						fg = ribbonBlue
						border = marathonAccent
					}
					btn.Border(3, border).Background(bg).TextColor(fg).Children(func() {
						ui.Text(c, ctaLabel).Font("Consolas").FontSize(14).FontWeight(700).TextColor(fg)
					}).OnClick(onCTA)
				})
			}
		})
	})
}

const scrollbarGutterWidth float32 = 12

// porcelainScroll attaches TrackScroll and reserves a dedicated lane for
// MyGo's overlay scrollbar only while content overflows (state.MaxY > 0),
// keeping full width when unscrollable while preventing scrollbar overlap.
func porcelainScroll(c *ui.Context, state *ui.ScrollState, body func()) ui.Element {
	sc := ui.Scroll(c)
	if state != nil {
		sc = sc.TrackScroll(state)
	}
	return sc.Children(func() {
		ui.Row(c).FillWidth().Gap(0).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Children(body)
			if state != nil && state.MaxY > 0 {
				ui.Box(c).Width(scrollbarGutterWidth).Shrink(0)
			}
		})
	})
}

func porcelainSwitch(c *ui.Context, on *bool) ui.Element {
	bg, thumb, align := rgb(0xCFD3CB), marathonWhite, ui.Start
	if *on {
		bg = marathonAccent
		thumb = marathonBlack
		align = ui.End
	}
	return ui.SwitchBase(c, on).Size(36, 20).Padding(2).Justify(align).Background(bg).Children(func() {
		ui.Box(c).Size(16, 16).Background(thumb)
	})
}

func porcelainIcon(c *ui.Context, glyph, label string) ui.Element {
	return ui.Button(c, "").Padding(0).Radius(0).Size(24, 24).Label(label).Tooltip(label).Shrink(0).Background(porcelain.Surface).Border(1, porcelain.Border).Children(func() {
		ui.Icon(c, porcelainGlyphs[glyph]).Size(15, 15)
	})
}

func porcelainPath(c *ui.Context, path string) {
	ui.Text(c, path).Font("Consolas").FontSize(13).TextColor(porcelain.TextMuted).FillWidth().SingleLine().Ellipsis("…").Tooltip(path)
}
