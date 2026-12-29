package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"

	"github.com/JieSmart/mygo-kubai-icons/all"
	"github.com/JieSmart/mygo-kubai-icons/kubai"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	repoURL     = "https://github.com/JieSmart/mygo-kubai-icons"
	docsURL     = "https://pkg.go.dev/github.com/JieSmart/mygo-kubai-icons/kubai"
	upstreamURL = "https://icons.kubai.design/"
	// compactWidth is the window width below which the sidebar folds into a drop-down and the details open in a dialog: three columns need about this much to fit their text.
	compactWidth = 1100
	// roomyWidth is the width from which the header has room for the install command beside the title.
	roomyWidth = 1280
)

var accents = []struct {
	key   string
	color s.Color
}{
	{"blue", kubai.DefaultColor},
	{"violet", s.Hex("#8B5CF6")},
	{"pink", s.Hex("#EC4899")},
	{"orange", s.Hex("#F97316")},
	{"green", s.Hex("#22C55E")},
	{"slate", s.Hex("#64748B")},
}

// links are the related sites the gallery lists in a block of their own, each with an icon of this package.
var links = []struct {
	name, url string
	icon      func() *kubai.Icon
}{
	{"Kubai Icons", upstreamURL, kubai.Shapes},
	{"MyGo", "https://mygo.run/", kubai.Rocket},
	{"Awesome MyGo", "https://awesomemygo.dev/", kubai.Star},
	{"AI Logo", "https://ailogo.yldm.ai/", kubai.Sparkles},
}

// categoryIcons is the icon each category shows in the sidebar.
var categoryIcons = map[string]func() *kubai.Icon{
	"files": kubai.Folder, "text": kubai.Bold, "interface": kubai.Bookmark, "layout": kubai.LayoutDashboard,
	"arrows": kubai.ArrowRight, "communication": kubai.Mail, "people": kubai.Hand, "clothing": kubai.Shirt,
	"security": kubai.Lock, "devices": kubai.Smartphone, "power": kubai.BatteryFull, "media": kubai.Camera,
	"music": kubai.Music, "charts": kubai.ChartBar, "commerce": kubai.CreditCard, "time": kubai.Clock,
	"weather": kubai.CloudSun, "nature": kubai.Flower, "animals": kubai.Dog, "home": kubai.Armchair,
	"kitchen": kubai.ChefHat, "buildings": kubai.BuildingOffice, "food": kubai.Burger, "travel": kubai.Compass,
	"transport": kubai.Car, "tools": kubai.Hammer, "development": kubai.Code, "science": kubai.Atom,
	"education": kubai.GraduationCap, "health": kubai.HeartPulse, "sports": kubai.Basketball,
	"games": kubai.Gamepad, "shapes": kubai.Shapes,
}

// gallery is the app's model. Every part the view shows is a signal: the view runs once, so
// what changes afterwards shows through the bindings those signals feed.
type gallery struct {
	query     *ui.Signal[string]
	category  *ui.Signal[string] // "" for every category
	accent    *ui.Signal[int]
	variant   *ui.Signal[int] // the layered set's look: Color or Soft
	style     *ui.Signal[int] // the style the grid shows: all.Style
	stroke    *ui.Signal[float64]
	lineVar   *ui.Signal[int] // the line style's variant: line.Variant
	size      *ui.Signal[float64]
	basesOnly *ui.Signal[bool]
	hoverAll  bool

	selected *ui.Signal[string] // the chosen icon's upstream name, "" for none
	active   *ui.Signal[bool]   // the toggled state the preview shows, for icons a click toggles
	dialog   *ui.Signal[bool]   // the details' dialog, open in a compact window
	copied   *ui.Signal[string] // what was copied last, the install command or a Go call

	st *stage // what plays on top of the pointer: the preview's loop, the icon chosen, the tour

	shown  []all.StyleEntry // the grid's icons, as last filtered
	shownK string
	counts map[string]int
	countK string
}

// newGallery starts on base icons only: about two icons in three are badged or slashed versions of a base, which would fill the first screen with one object five times over. Each base lists its versions in the details, and a search looks through all of them.
func newGallery() *gallery {
	// The defaults are the code's: a 24 DIP icon with the regular stroke, which Options{Size: 0}
	// and Options{Stroke: 0} both mean.
	return &gallery{
		query: ui.NewSignal(""), category: ui.NewSignal(""), accent: ui.NewSignal(0),
		variant: ui.NewSignal(0), style: ui.NewSignal(int(all.Layered)), stroke: ui.NewSignal(2.0),
		lineVar: ui.NewSignal(0), size: ui.NewSignal(24.0), basesOnly: ui.NewSignal(true),
		selected: ui.NewSignal(""), active: ui.NewSignal(false),
		dialog: ui.NewSignal(false), copied: ui.NewSignal(""), st: newStage(),
	}
}

// basesShown reports whether the grid leaves out the versions: with the switch on and no search, as a search for a version must find it.
func (g *gallery) basesShown() bool {
	return g.basesOnly.Peek() && strings.TrimSpace(g.query.Peek()) == ""
}

// browse lists the current style's icons, in name order.
func (g *gallery) browse() []all.StyleEntry {
	return all.Browse(all.Style(g.style.Peek()))
}

// filtered returns the icons of the current style that the search, the category and the
// base-only switch leave.
func (g *gallery) filtered() []all.StyleEntry {
	q := strings.ToLower(strings.TrimSpace(g.query.Peek()))
	bases, category := g.basesShown(), g.category.Peek()
	key := fmt.Sprintf("%d\x00%s\x00%s\x00%v", g.style.Peek(), q, category, bases)
	if g.shown != nil && key == g.shownK {
		return g.shown
	}
	g.shown = g.shown[:0]
	for _, e := range g.browse() {
		if category != "" && e.Category != category {
			continue
		}
		if bases && !isBase(e) {
			continue
		}
		if q == "" || strings.Contains(e.Name, q) || strings.Contains(strings.ToLower(e.GoName), q) || strings.Contains(e.Zh, q) {
			g.shown = append(g.shown, e)
		}
	}
	g.shownK = key
	return g.shown
}

// categoryCounts counts the icons of each category in the current style, all of them under "".
func (g *gallery) categoryCounts() map[string]int {
	bases := g.basesShown()
	key := fmt.Sprintf("%v\x00%d", bases, g.style.Peek())
	if g.counts != nil && g.countK == key {
		return g.counts
	}
	g.counts = map[string]int{}
	for _, e := range g.browse() {
		if bases && !isBase(e) {
			continue
		}
		g.counts[e.Category]++
		g.counts[""]++
	}
	g.countK = key
	return g.counts
}

// chosen is the icon the details show.
func (g *gallery) chosen() (all.StyleEntry, bool) {
	name := g.selected.Peek()
	for _, e := range g.browse() {
		if e.Name == name {
			return e, true
		}
	}
	return all.StyleEntry{}, false
}

// choose picks an icon. The grid follows the choice by itself: watchChoice asks it to bring the
// icon into view, or the base icon it is a version of when the grid shows bases only.
func (g *gallery) choose(name string) {
	if name == g.selected.Peek() {
		return
	}
	g.selected.Set(name)
	g.active.Set(false)
}

// findEntry is the place of the icon named name among entries, -1 for none.
func findEntry(entries []all.StyleEntry, name string) int {
	for i, e := range entries {
		if e.Name == name {
			return i
		}
	}
	return -1
}

func (g *gallery) copy(text string) {
	ui.Current().WriteClipboard(text)
	g.copied.Set(text)
}

// view builds the window once. What changes afterwards shows through the bindings the signals
// feed: the grid's items, the labels and counts, the details.
func (g *gallery) view() {
	w := say()
	size := ui.Current().Size()
	compact := ui.NewMemo(func() bool { return size.Get().Width < compactWidth })
	roomy := ui.NewMemo(func() bool { return size.Get().Width >= roomyWidth })
	// The icons the search leaves, made again as the search, the category or the style changes.
	entries := ui.NewMemoFunc(func() []all.StyleEntry { return g.filtered() }, slices.Equal)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		g.header(w, compact, roomy)
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
			ui.Show(ui.NewMemo(func() bool { return !compact.Get() }), func() { g.sidebar(w) })
			// The column takes the row's height, so that the grid under the toolbar scrolls its
			// rows within it rather than growing the window's content.
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill)).Children(func() {
				g.toolbar(w, compact)
				g.gridView(w, entries)
			})
			ui.Show(ui.NewMemo(func() bool { return !compact.Get() }), func() {
				ui.Column().Style(s.Width(340), s.Shrink(0), s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface)).Children(func() {
					g.detail(w)
				})
			})
		})
		ui.Show(compact.Get, func() { g.linksBar(w) })
		g.footer(w, entries)
	})
	g.watchPulse()
	g.playPreview()
	g.tourIcons()
	ui.Dialog(g.dialog, func(panel ui.Element) {
		panel.Style(s.Width(ui.NewMemo(func() float32 { return min(size.Get().Width-32, 420) })))
		g.detail(w)
	})
	// The clean way to open the dialog: choosing an icon in a compact window.
	ui.Effect(func() {
		if !compact.Get() {
			return
		}
		if _, ok := g.chosen(); ok {
			g.dialog.Set(true)
		}
	})
}

func (g *gallery) header(w words, compact, roomy *ui.Memo[bool]) {
	ui.Row().Style(s.Padding(14, 20), s.Gap(14), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		kubai.Shapes().View(kubai.Options{Size: 34, Label: w.title})
		ui.Column().Style(s.Gap(2), s.Shrink(1)).Children(func() {
			ui.Text(w.title).Style(s.FontSize(18), s.FontWeight(s.Bold))
			ui.Show(ui.NewMemo(func() bool { return !compact.Get() }), func() {
				ui.Text(fmt.Sprintf(w.tagline, all.Total())).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			})
		})
		ui.Spacer()
		ui.Show(roomy.Get, func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Padding(6, 6, 6, 12), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
				ui.Text(w.install).Style(s.Font("monospace"), s.FontSize(12)).Selectable()
				ui.Button(ui.NewMemo(func() string {
					if g.copied.Get() == w.install {
						return w.copied
					}
					return w.copy
				})).OnClick(func() { g.copy(w.install) })
			})
		})
		ui.Link(w.github, repoURL)
		ui.Link(w.docs, docsURL)
		ui.Button(w.otherLang).OnClick(func() {
			if w.zh {
				mygo.App.SetLocale("en")
			} else {
				mygo.App.SetLocale("zh-Hans")
			}
		})
	})
}

func (g *gallery) sidebar(w words) {
	// The two-tone set names no categories, so the sidebar holds only the links for it.
	ui.Column().Style(s.Width(232), s.Shrink(0), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Show(ui.NewMemo(func() bool { return needsCategory(all.Style(g.style.Get())) }), func() {
			ui.ScrollView().Style(s.Grow(1)).Children(func() {
				ui.Column().Style(s.Padding(12, 10), s.Gap(2)).Children(func() {
					g.categoryRow(w, "", w.all, kubai.Shapes)
					ui.Box().Style(s.Height(8))
					for _, cat := range all.Categories {
						g.categoryRow(w, cat.ID, w.categoryName(cat.ID), categoryIcons[cat.ID])
					}
				})
			})
		}, func() {
			ui.Spacer()
		})
		g.linksBlock(w)
	})
}

// categoryRow is one sidebar item: an icon, a name and a count, lit while it is the category
// shown or while the pointer is over it.
func (g *gallery) categoryRow(w words, id, label string, icon func() *kubai.Icon) {
	chosen := ui.NewMemo(func() bool { return g.category.Get() == id })
	hovered := ui.NewSignal(false)
	count := ui.NewMemo(func() int { return g.categoryCounts()[id] })
	ui.Row().
		Style(
			s.Gap(10), s.Align(s.Center), s.Padding(6, 10), s.Radius(8), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				switch {
				case chosen.Get():
					return s.Background(s.Palette.SurfacePressed)
				case hovered.Get():
					return s.Background(s.Palette.SurfaceHover)
				}
				return s.Attr{}
			}),
		).
		Label(label).
		OnHover(hovered.Set).
		OnClick(func() {
			g.category.Set(id)
			g.shown = nil
		}).
		Children(func() {
			// The categories keep the default look whatever the toolbar sets, so that a switch redraws only the icons it shows.
			icon().View(kubai.Options{Size: 20, NoShadow: true, Hovered: hovered})
			ui.Text(label).Style(
				s.FontSize(13), s.Grow(1), s.MaxLines(1),
				s.FontWeight(func() s.Weight {
					if chosen.Get() {
						return s.Bold
					}
					return s.Regular
				}),
			)
			ui.Textf("%d", count).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
}

// linksBlock lists the related sites under the categories, where it stays as they scroll.
func (g *gallery) linksBlock(w words) {
	ui.Column().Style(s.Padding(14, 20), s.Gap(10), s.Shrink(0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Text(w.links).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		for _, l := range links {
			icon, name, url := l.icon, l.name, l.url
			hovered := ui.NewSignal(false)
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).OnHover(hovered.Set).Children(func() {
				icon().View(kubai.Options{Size: 20, NoShadow: true, Hovered: hovered})
				ui.Link(name, url).Style(s.FontSize(13))
			})
		}
	})
}

// linksBar is the same list as a row above the footer, for a compact window, which has no sidebar.
func (g *gallery) linksBar(w words) {
	ui.Row().Style(s.Padding(8, 20), s.Gap(14), s.Wrap(true), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Text(w.links).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
		for _, l := range links {
			ui.Link(l.name, l.url).Style(s.FontSize(12))
		}
	})
}

func (g *gallery) toolbar(w words, compact *ui.Memo[bool]) {
	ui.Column().Style(s.Padding(12, 16), s.Gap(10), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.SearchField(g.query).Placeholder(w.search).Label(w.search).Style(s.Grow(1))
			ui.Show(ui.NewMemo(func() bool {
				return compact.Get() && needsCategory(all.Style(g.style.Get()))
			}), func() {
				names := make([]string, 0, len(all.Categories)+1)
				names = append(names, w.all)
				for _, cat := range all.Categories {
					names = append(names, w.categoryName(cat.ID))
				}
				picked := ui.NewSignal(w.all)
				// The drop-down names a category as the sidebar does, so the two follow one signal.
				ui.Effect(func() {
					picked.Set(w.categoryName(g.category.Get()))
					if g.category.Get() == "" {
						picked.Set(w.all)
					}
				})
				ui.Select(picked, names).Label(w.category).OnChange(func() {
					g.category.Set("")
					for _, cat := range all.Categories {
						if w.categoryName(cat.ID) == picked.Peek() {
							g.category.Set(cat.ID)
						}
					}
					g.shown = nil
				})
			})
		})
		ui.Row().Style(s.Gap(14), s.Align(s.Center), s.Wrap(true)).Children(func() {
			// The style switch comes first: it decides which of the controls beside it apply.
			ui.Segmented(g.style, w.styleLabel(all.Layered), w.styleLabel(all.TwoTone), w.styleLabel(all.LineStyle)).
				Label(w.style).
				OnChange(func() {
					// A category or a composite of one style need not exist in the next.
					g.category.Set("")
					g.selected.Set("")
					g.active.Set(false)
					g.shown = nil
				})
			ui.Row().Style(s.Gap(6)).Children(func() {
				for i, a := range accents {
					g.swatch(i, a.color, w.accents[i])
				}
			})
			// What each style lets one set: the layered set its look, the line set its variant and
			// stroke; the two-tone set only its colours, which the swatches give.
			ui.Show(ui.NewMemo(func() bool { return all.Style(g.style.Get()) == all.Layered }), func() {
				ui.Segmented(g.variant, w.color, w.soft).Label(w.look)
			})
			ui.Show(ui.NewMemo(func() bool { return all.Style(g.style.Get()) == all.LineStyle }), func() {
				ui.Segmented(g.lineVar, w.lineOutline, w.lineDuo, w.lineFill, w.lineTint).Label(w.variant)
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Slider(g.stroke, 1, 3).Label(w.stroke).Style(s.Width(80)).Step(0.25)
					ui.Textf("%.3g", ui.NewMemo(func() float64 { return g.stroke.Get() })).
						Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(24))
				})
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Slider(g.size, 16, 64).Label(w.size).Style(s.Width(96))
				ui.Textf("%.0f", ui.NewMemo(func() float64 { return g.size.Get() })).
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Width(20))
			})
			ui.Spacer()
			// Only the layered set has composites to hide.
			ui.Show(ui.NewMemo(func() bool { return all.Style(g.style.Get()) == all.Layered }), func() {
				// A search looks through every version, so the switch has nothing to do meanwhile.
				searching := ui.NewMemo(func() bool { return strings.TrimSpace(g.query.Get()) != "" })
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Switch(g.basesOnly, w.basesOnly).Disabled(searching)
					ui.Text(w.basesOnly).Style(
						s.FontSize(13), s.MaxLines(1),
						s.TextColor(func() s.Color {
							if searching.Get() {
								return s.Palette.TextMuted
							}
							return s.Palette.Text
						}),
					)
				})
			})
		})
	})
}

// swatch is one accent's circle, with a border while it is the one chosen.
func (g *gallery) swatch(i int, color s.Color, label string) {
	chosen := ui.NewMemo(func() bool { return g.accent.Get() == i })
	ui.Box().
		Style(
			s.Width(20), s.Height(20), s.Radius(10), s.Background(color), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				if chosen.Get() {
					return s.Of(s.BorderWidth(2), s.BorderColor(s.Palette.Text))
				}
				return s.Attr{}
			}),
		).
		Label(label).
		Tooltip(label).
		OnClick(func() { g.accent.Set(i) })
}

func (g *gallery) gridView(w words, entries *ui.Memo[[]all.StyleEntry]) {
	// The grid sits in the grown column itself, not in a branch of ui.Show: a branch is a group
	// that takes its content's height, and a grid needs a bounded parent to scroll its rows.
	grid := ui.GridView(entries, func(e all.StyleEntry) string { return e.Name }, func(e all.StyleEntry, r ui.ListRow) {
		g.card(w, e)
	}).
		CellSize(float32(g.size.Peek())+88, float32(g.size.Peek())+60).
		Select(g.selected).
		Style(s.Grow(1), s.Padding(4, 12))
	// Bring the chosen icon into view: the icon itself, or the base icon it is a version of when
	// the grid shows bases only. A grid knows its rows only once a frame laid it out, so the ask
	// comes after the frame, which also covers a choice the app made before mounting, as -pick.
	// It asks once per choice, so a window at rest stays so.
	scrolled := ""
	ui.AfterFrame(func() {
		name := g.selected.Get()
		if name == "" || name == scrolled || !grid.Valid() {
			return
		}
		scrolled = name
		shown := entries.Get()
		at := findEntry(shown, name)
		if at < 0 {
			if e, ok := g.chosen(); ok {
				at = findEntry(shown, e.Base)
			}
		}
		if at >= 0 {
			grid.ScrollTo(at, s.Center)
		}
	})
	ui.Show(ui.NewMemo(func() bool { return len(entries.Get()) == 0 }), func() {
		ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(w.empty).Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}

// card is one icon in the grid: the icon at the toolbar's size, its name under it, lit while the
// pointer is over it or while it is chosen.
func (g *gallery) card(w words, e all.StyleEntry) {
	hovered := ui.NewSignal(false)
	chosen := ui.NewMemo(func() bool { return g.selected.Get() == e.Name })
	card := ui.Column().
		Style(
			s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(8), s.Radius(10),
			s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				switch {
				case chosen.Get():
					return s.Background(s.Palette.SurfacePressed)
				case hovered.Get():
					return s.Background(s.Palette.SurfaceHover)
				}
				return s.Attr{}
			}),
		).
		Tooltip(e.Name).
		OnHover(hovered.Set).
		OnClick(func() { g.choose(e.Name) })
	// The tour plays what shows, so each card tells whether it does.
	g.trackInView(e.Name, card.InView(ui.InViewOptions{Amount: 0.8}))
	card.Children(func() {
		// What plays on its own joins the pointer: the icon just chosen, the tour's, or every one
		// while the flags hold them.
		plays := ui.NewMemo(func() bool { return hovered.Get() || g.beat(e.Name) })
		g.draw(e, float32(g.size.Peek()), plays)
		ui.Text(w.label(e)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
	})
}

func (g *gallery) footer(w words, entries *ui.Memo[[]all.StyleEntry]) {
	ui.Row().Style(s.Padding(8, 20), s.Gap(6), s.Align(s.Center), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Text(ui.NewMemo(func() string {
			shown, total := len(entries.Get()), all.Counts()[all.Style(g.style.Get())]
			count := fmt.Sprintf(w.count, shown, total)
			if g.basesShown() {
				count = fmt.Sprintf(w.countBases, shown, total)
			}
			status := w.hint
			if !ui.Current().Preferences().Hover() {
				status = w.hintTouch
			}
			if copied := g.copied.Get(); copied != "" {
				status = fmt.Sprintf(w.copiedCall, copied)
			}
			return count + " · " + status
		})).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Shrink(1))
		ui.Spacer()
		muted := func(text string) {
			ui.Text(text).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
		muted(w.credit)
		ui.Link(w.upstream, upstreamURL).Style(s.FontSize(12))
		muted("(" + w.mit + ") · " + w.unofficial + " · " + w.drawnBy)
	})
}
