package main

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yldm-tech/mygo-kubai-icons/all"
)

// detail shows the chosen icon: large, its names, the Go code that shows it as the toolbar sets
// it, and the other versions of its base icon where its style has them.
func (g *gallery) detail(c *ui.Context, w words) {
	t := c.Theme()
	e, ok := g.chosen()
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).Padding(20).Gap(16).Children(func() {
			if !ok {
				ui.Column(c).Gap(14).Padding(40, 8).Center().Children(func() {
					ui.Text(c, w.pick).FontSize(13).TextColor(t.TextMuted).Wrap()
				})
				return
			}

			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, w.label(e)).FontSize(18).Bold().Wrap()
				ui.Text(c, g.subtitle(w, e)).FontSize(12).TextColor(t.TextMuted)
			})

			stage := ui.Column(c).Height(220).Center().Gap(14).Radius(14).Background(t.Background).Border(1, t.Border)
			stage.Children(func() {
				g.drawActive(c, e, 112, g.demo(c, e.Name, stage.Hovered()), g.active)
				hint := w.previewDemo
				switch prefs := c.Preferences(); {
				case prefs.ReduceMotion:
					hint = w.previewHint // no loop then, the pointer plays it
				case !prefs.Hover():
					hint = w.previewDemoTouch
				}
				ui.Text(c, hint).FontSize(11).TextColor(t.TextMuted)
			})
			if g.taps(e) {
				ui.Toggle(c, &g.active, w.active)
			}

			ui.Column(c).Gap(8).Children(func() {
				row := func(k, v string, mono bool) {
					ui.Row(c).Gap(10).AlignItems(ui.Baseline).Children(func() {
						ui.Text(c, k).FontSize(12).TextColor(t.TextMuted).Width(52)
						txt := ui.Text(c, v).FontSize(12).Selectable().Wrap().Shrink(1)
						if mono {
							txt.Font("monospace")
						}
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
			ui.Column(c).Gap(8).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Children(func() {
					ui.Text(c, w.code).FontSize(12).Bold()
					ui.Spacer(c)
					label := w.copyCode
					if g.copied == code {
						label = w.copied
					}
					if ui.PrimaryButton(c, label).Clicked() {
						g.copy(c, code)
					}
				})
				pal := lightCode
				if t.Dark {
					pal = darkCode
				}
				ui.Box(c).Padding(12, 14).Radius(10).Background(t.Background).Border(1, t.Border).Children(func() {
					ui.RichText(c, highlight(strings.ReplaceAll(code, "\t", "  "), pal)...).Font("monospace").FontSize(12).LineHeight(1.5).Selectable()
				})
			})

			versions := g.versions(e)
			if len(versions) > 1 {
				ui.Column(c).Gap(8).Children(func() {
					ui.Textf(c, "%s · %d", w.variants, len(versions)).FontSize(12).Bold()
					ui.Grid(c).Columns(5).Gap(6).Children(func() {
						for _, v := range versions {
							cell := ui.Column(c.Key("v-" + v.Name)).Center().Padding(8).Radius(8).Cursor(ui.CursorPointer).Tooltip(w.label(v))
							switch {
							case v.Name == e.Name:
								cell.Background(t.SurfacePressed).Border(1, t.Accent)
							case cell.Hovered():
								cell.Background(t.SurfaceHover)
							}
							if cell.Clicked() {
								g.choose(v.Name)
							}
							cell.Children(func() {
								g.draw(c, v, 28, cell.Hovered())
							})
						}
					})
				})
			}
		})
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
	if g.browse == nil || g.browseStyle != g.style {
		g.browse, g.browseStyle = all.Browse(all.Style(g.style)), g.style
	}
	var out []all.StyleEntry
	for _, v := range g.browse {
		if v.Base == e.Base {
			out = append(out, v)
		}
	}
	return out
}
