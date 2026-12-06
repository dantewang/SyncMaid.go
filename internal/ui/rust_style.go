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

func porcelainChoice(c *ui.Context, glyph, title, body string, selected, disabled bool, choose func()) ui.Element {
	e := ui.ButtonBase(c).Label(title).FillWidth().Justify(ui.Start).Gap(12).Padding(8, 12).MinHeight(58).Disabled(disabled)
	bg, border := porcelain.Surface, porcelain.Border
	if selected {
		bg, border = marathonAccentTint, marathonBlack
	} else if e.Pressed() {
		bg = porcelain.SurfacePressed
	} else if e.Hovered() {
		bg = porcelain.SurfaceHover
	}
	return e.Border(1, border).Background(bg).Children(func() {
		ui.Icon(c, porcelainGlyphs[glyph]).Size(20, 20)
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(14).FontWeight(600)
			ui.Text(c, body).FontSize(12).TextColor(porcelain.TextMuted)
		})
	}).OnClick(choose)
}

func porcelainButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Padding(5, 10).TextColor(porcelain.Text).Children(func() {
		ui.Text(c, text).FontSize(14)
	})
	bg, border := porcelain.Surface, porcelain.Border
	if b.Pressed() {
		bg = porcelain.SurfacePressed
	} else if b.Hovered() {
		bg, border = porcelain.SurfaceHover, marathonBlack
	}
	return b.Border(1, border).Background(bg)
}

func porcelainPrimaryButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Padding(5, 12).TextColor(marathonBlack).Children(func() {
		ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(marathonBlack)
	})
	bg := marathonAccent
	if b.Pressed() {
		bg = marathonAccentPressed
	} else if b.Hovered() {
		bg = marathonAccentHover
	}
	return b.Border(1, bg).Background(bg)
}

func ribbonInkButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Padding(5, 12)
	bg, border, fg := marathonBlack, marathonBlack, marathonWhite
	if b.Pressed() {
		bg, border, fg = marathonAccentPressed, marathonBlack, marathonBlack
	} else if b.Hovered() {
		bg, border, fg = marathonAccent, marathonBlack, marathonBlack
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(fg)
	})
}

func porcelainCompactButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(28).Padding(0, 10).TextColor(porcelain.Text).Children(func() {
		ui.Text(c, text).FontSize(12)
	})
	bg, border := porcelain.Surface, porcelain.Border
	if b.Pressed() {
		bg = porcelain.SurfacePressed
	} else if b.Hovered() {
		bg, border = porcelain.SurfaceHover, marathonBlack
	}
	return b.Border(1, border).Background(bg)
}

func ribbonDangerButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Padding(5, 12)
	bg, border, fg := marathonInterceptTint, porcelain.Danger, porcelain.Danger
	if b.Pressed() {
		bg, border, fg = rgb(0xC91454), rgb(0xC91454), marathonWhite
	} else if b.Hovered() {
		bg, border, fg = porcelain.Danger, porcelain.Danger, marathonWhite
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(14).FontWeight(600).TextColor(fg)
	})
}

func porcelainSegment(c *ui.Context, text string, selected bool, glyph ...string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Selected(selected).Gap(6).Padding(5, 10)
	bg, border, fg := porcelain.Surface, porcelain.Border, porcelain.TextMuted
	if selected {
		bg, border, fg = marathonAccentTint, marathonBlack, marathonBlack
	} else if b.Pressed() {
		bg, fg = porcelain.SurfacePressed, porcelain.Text
	} else if b.Hovered() {
		bg, fg = porcelain.SurfaceHover, porcelain.Text
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		if len(glyph) > 0 && porcelainGlyphs[glyph[0]] != nil {
			ui.Icon(c, porcelainGlyphs[glyph[0]]).Size(15, 15)
		}
		ui.Text(c, text).FontSize(13).TextColor(fg)
	})
}

func marathonBadge(c *ui.Context, text string, bg, fg ui.Color) ui.Element {
	return ui.Box(c).Background(bg).Padding(2, 7).Shrink(0).Children(func() {
		ui.Text(c, text).Font("Consolas").FontSize(11).FontWeight(700).TextColor(fg).SingleLine()
	})
}

func marathonDarkButton(c *ui.Context, text string) ui.Element {
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(30).Padding(0, 12)
	bg, border, fg := marathonDarkCtrl, marathonBlackLine, marathonWhite
	if b.Pressed() {
		bg, border = marathonBlack2, marathonAccent
	} else if b.Hovered() {
		bg, border = marathonDarkHover, marathonAccent
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(12).FontWeight(600).TextColor(fg)
	})
}

func marathonDarkToggle(c *ui.Context, text string, active bool) ui.Element {
	if !active {
		return marathonDarkButton(c, text)
	}
	b := ui.ButtonBase(c).Label(text).Radius(0).Height(30).Padding(0, 12)
	bg, border, fg := marathonAccent, marathonAccent, marathonBlack
	if b.Pressed() {
		bg, border = marathonAccentPressed, marathonAccentPressed
	} else if b.Hovered() {
		bg, border = marathonAccentHover, marathonAccentHover
	}
	return b.Border(1, border).Background(bg).TextColor(fg).Children(func() {
		ui.Text(c, text).FontSize(12).FontWeight(700).TextColor(fg)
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
		ui.Column(c).FillWidth().Background(marathonWhite).Padding(18, 22).Gap(10).Children(body)
		if footLeft == nil && ctaLabel == "" {
			return
		}
		ui.Row(c).FillWidth().MinHeight(ctaHeight).AlignItems(ui.Stretch).Gap(0).Children(func() {
			ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Background(marathonWhite).BorderWidth(1, 0, 0, 0).BorderColor(marathonHairline).Padding(10, 22).AlignItems(ui.Center).Gap(8).Children(func() {
				if footLeft != nil {
					footLeft()
				}
			})
			if ctaLabel != "" {
				btn := ui.ButtonBase(c).Label(ctaLabel).Radius(0).MinWidth(156).Height(ctaHeight).Padding(0, 22).Disabled(ctaDisabled)
				bg, fg := marathonBlack, marathonWhite
				var border ui.Color = marathonBlack
				var bw float32 = 0
				if ctaDanger {
					fg = marathonWhite
					if btn.Hovered() || btn.Pressed() {
						bg = marathonMirror
						border = marathonWhite
						bw = 2
					}
				} else if btn.Hovered() || btn.Pressed() {
					bg = marathonDarkCtrl
					fg = marathonAccent
					border = marathonWhite
					bw = 2
				}
				if bw > 0 {
					btn = btn.Border(bw, border)
				}
				btn.Background(bg).TextColor(fg).Children(func() {
					ui.Text(c, ctaLabel).Font("Consolas").FontSize(14).FontWeight(700).TextColor(fg)
				}).OnClick(onCTA)
			}
		})
	})
}

// marathonInvNotchCard renders an Inverted Pitch-Black (#060708) NotchCard intended for White (#FFFFFF) stages.
func marathonInvNotchCard(c *ui.Context, body func(), footLeft func(), ctaLabel string, ctaDanger, ctaDisabled bool, onCTA func()) ui.Element {
	return ui.Column(c).FillWidth().Gap(0).Children(func() {
		ui.Column(c).FillWidth().Background(marathonBlack).Padding(18, 22).Gap(8).Children(body)
		ui.Row(c).FillWidth().MinHeight(48).AlignItems(ui.Stretch).Gap(0).Children(func() {
			ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Background(marathonBlack).BorderWidth(1, 0, 0, 0).BorderColor(marathonBlackLine).Padding(9, 22).AlignItems(ui.Center).Gap(8).Children(func() {
				if footLeft != nil {
					footLeft()
				}
			})
			if ctaLabel != "" {
				btn := ui.ButtonBase(c).Label(ctaLabel).Radius(0).MinWidth(156).Height(48).Padding(0, 22).Disabled(ctaDisabled)
				bg, fg := marathonWhite, marathonBlack
				var border ui.Color = marathonWhite
				var bw float32 = 0
				if ctaDanger {
					fg = marathonMirror
					if btn.Hovered() || btn.Pressed() {
						bg = marathonMirror
						fg = marathonWhite
						border = marathonBlack
						bw = 2
					}
				} else if btn.Hovered() || btn.Pressed() {
					bg = marathonAccent
					fg = marathonBlack
					border = marathonBlack
					bw = 2
				}
				if bw > 0 {
					btn = btn.Border(bw, border)
				}
				btn.Background(bg).TextColor(fg).Children(func() {
					ui.Text(c, ctaLabel).Font("Consolas").FontSize(14).FontWeight(700).TextColor(fg)
				}).OnClick(onCTA)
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

func porcelainPrimaryIcon(c *ui.Context, glyph, label string) ui.Element {
	return ui.PrimaryButton(c, "").Padding(0).Radius(0).Size(24, 24).Label(label).Tooltip(label).Shrink(0).Children(func() {
		ui.Icon(c, porcelainGlyphs[glyph]).Size(15, 15)
	})
}

func porcelainPath(c *ui.Context, path string) {
	ui.Text(c, path).Font("Consolas").FontSize(13).TextColor(porcelain.TextMuted).FillWidth().SingleLine().Ellipsis("…").Tooltip(path)
}
