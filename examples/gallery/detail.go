package main

import (
	"strings"

	s "github.com/egoist/mygo/style"

	"github.com/JieSmart/mygo-kubai-icons/all"
	"github.com/egoist/mygo/ui"
)

// detail shows the chosen icon: large, its names, the Go code that shows it as the toolbar sets
// it, and the other versions of its base icon where its style has them.
func (g *gallery) detail(w words) {
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Padding(20), s.Gap(16)).Children(func() {
			e, ok := g.chosen()
			ui.Show(ui.NewMemo(func() bool { return !ok }), func() {
				ui.Column().Style(s.Gap(14), s.Padding(40, 8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(w.pick).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Wrap(true))
				})
			}, func() {
				g.detailOf(w, e)
			})
		})
	})
}

// detailOf shows one icon chosen: the stage it plays on, its names, its code and its versions.
func (g *gallery) detailOf(w words, e all.StyleEntry) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(w.label(e)).Style(s.FontSize(18), s.FontWeight(s.Bold), s.Wrap(true))
		ui.Text(g.subtitle(w, e)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})

	// The stage plays the icon on its own where there is no pointer to hover with, and under the
	// pointer as every icon does.
	hovered := ui.NewSignal(false)
	ui.Column().
		Style(s.Height(220), s.Align(s.Center), s.Justify(s.Center), s.Gap(14), s.Radius(14),
			s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
		OnHover(hovered.Set).
		Children(func() {
			// The stage plays the icon on its own while nothing hovers it, so that a visitor who
			// cannot hover still sees it move.
			plays := ui.NewMemo(func() bool { return hovered.Get() || g.st.demo.Get() })
			g.drawActive(e, 112, plays)
			ui.Text(ui.NewMemo(func() string {
				switch prefs := ui.Current().Preferences(); {
				case prefs.ReduceMotion:
					return w.previewHint
				case !prefs.Hover():
					return w.previewDemoTouch
				}
				return w.previewDemo
			})).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	if g.taps(e) {
		ui.Toggle(g.active, w.active)
	}

	ui.Column().Style(s.Gap(8)).Children(func() {
		row := func(k, v string, mono bool) {
			ui.Row().Style(s.Gap(10), s.Align(s.Baseline)).Children(func() {
				ui.Text(k).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(52))
				text := s.Of(s.FontSize(12), s.Wrap(true), s.Shrink(1))
				if mono {
					text = s.Of(text, s.Font("monospace"))
				}
				ui.Text(v).Style(text).Selectable()
			})
		}
		row(w.name, e.Name, true)
		row(w.function, packageName(e.Style)+"."+e.GoName+"()", true)
		if needsCategory(e.Style) && e.Category != "" {
			row(w.inCategory, w.categoryName(e.Category), false)
		}
		row(w.style, w.styleLabel(e.Style), false)
	})

	code := g.code(e)
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text(w.code).Style(s.FontSize(12), s.FontWeight(s.Bold))
			ui.Spacer()
			ui.PrimaryButton(ui.NewMemo(func() string {
				if g.copied.Get() == code {
					return w.copied
				}
				return w.copyCode
			})).OnClick(func() { g.copy(code) })
		})
		ui.Box().
			Style(s.Padding(12, 14), s.Radius(10), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
			Children(func() {
				ui.RichText(func() {
					ui.Spans(func() []ui.Span {
						return highlight(strings.ReplaceAll(code, "\t", "  "), codePaletteFor(ui.Current().Theme().Dark))
					}).Style(s.Font("monospace"))
				}).Style(s.FontSize(12), s.LineHeight(1.5)).Selectable()
			})
	})

	versions := g.versions(e)
	ui.Show(ui.NewMemo(func() bool { return len(versions) > 1 }), func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Textf("%s · %d", w.variants, len(versions)).Style(s.FontSize(12), s.FontWeight(s.Bold))
			ui.Column().Style(s.Columns(s.Repeat(5, s.Fr(1))), s.Gap(6)).Children(func() {
				for _, v := range versions {
					g.versionCell(w, e, v)
				}
			})
		})
	})
}

// versionCell is one version of the icon's base: a small icon that chooses it.
func (g *gallery) versionCell(w words, e, v all.StyleEntry) {
	hovered := ui.NewSignal(false)
	current := ui.NewMemo(func() bool { return g.selected.Get() == v.Name })
	ui.Column().
		Style(
			s.Align(s.Center), s.Justify(s.Center), s.Padding(8), s.Radius(8), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				switch {
				case current.Get():
					return s.Of(s.Background(s.Palette.SurfacePressed), s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
				case hovered.Get():
					return s.Background(s.Palette.SurfaceHover)
				}
				return s.Attr{}
			}),
		).
		Tooltip(w.label(v)).
		OnHover(hovered.Set).
		OnClick(func() { g.choose(v.Name) }).
		Children(func() {
			g.draw(v, 28, hovered)
		})
}

// subtitle is the line under the icon's name: its category in the styles that name one, then
// the style's name.
func (g *gallery) subtitle(w words, e all.StyleEntry) string {
	var parts []string
	if needsCategory(e.Style) && e.Category != "" {
		parts = append(parts, w.categoryName(e.Category))
	}
	parts = append(parts, w.styleLabel(e.Style))
	return strings.Join(parts, " · ")
}

// versions lists the base icon of e and every composite of it, which only the layered set has:
// the other two styles list the icon alone.
func (g *gallery) versions(e all.StyleEntry) []all.StyleEntry {
	if e.Style != all.Layered {
		return []all.StyleEntry{e}
	}
	var out []all.StyleEntry
	for _, v := range g.browse() {
		if v.Base == e.Base {
			out = append(out, v)
		}
	}
	return out
}
