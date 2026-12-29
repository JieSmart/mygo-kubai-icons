// Package all lists every icon of the module, for galleries and pickers that look icons up by
// name: the layered icons in package kubai, the two-tone ones in package duotone, and the line
// ones in package line. Importing it keeps every icon in the executable; a program that names
// its icons should call their functions in the style's own package instead.
//
// The three styles are indexed apart, as their icons differ: the layered set has 3136 with its
// badged and slashed composites, Duotone 808, Line 1444. Browse returns one style's icons
// through a single type whatever the style, for a gallery or picker that switches between them;
// Lookup finds a name across all three.
package all

import (
	"github.com/JieSmart/mygo-kubai-icons/duotone"
	"github.com/JieSmart/mygo-kubai-icons/kubai"
	"github.com/JieSmart/mygo-kubai-icons/line"
)

// Style is one of the three looks the icons come in.
type Style uint8

const (
	// Layered is the colour style of package kubai: the accent at full strength, white marks,
	// a drop shadow, badged and slashed composites.
	Layered Style = iota
	// TwoTone is the two-tone style of package duotone: a light body with accents in the
	// primary colour, on a 16 grid.
	TwoTone
	// LineStyle is the line style of package line: strokes on a 24 grid after SF Symbols, in
	// four variants.
	LineStyle
)

// String returns the style's upstream name.
func (s Style) String() string {
	switch s {
	case TwoTone:
		return "duotone"
	case LineStyle:
		return "line"
	}
	return "kubai"
}

// Styles lists the three styles in the order the module has them.
var Styles = []Style{Layered, TwoTone, LineStyle}

// A StyleEntry is one icon of one style, in the shape a gallery or picker browses: its style, its
// upstream id and name in Chinese, its base icon where the style has composites, and its category
// where the style names one. The icon itself is reached through the style's own type, since the
// three do not share one.
type StyleEntry struct {
	Style Style
	Name  string
	Zh    string
	// Base is the base icon this one composes; its own name for a base icon. The two-tone style
	// has no composites, so it is always the name.
	Base string
	// Category is upstream's category id, or "" when the style does not name one.
	Category string
	// GoName is the name of the icon's function in its style's package.
	GoName string

	layered  *Entry
	twoTone  *DuotoneEntry
	lineIcon *LineEntry
}

// Icon returns the icon as its style's own type: a *kubai.Icon, *duotone.Icon or *line.Icon.
func (e StyleEntry) Icon() any {
	switch e.Style {
	case TwoTone:
		if e.twoTone != nil {
			return e.twoTone.Icon()
		}
	case LineStyle:
		if e.lineIcon != nil {
			return e.lineIcon.Icon()
		}
	default:
		if e.layered != nil {
			return e.layered.Icon()
		}
	}
	return nil
}

// Layered returns the icon as a *kubai.Icon, or nil when the entry is of another style.
func (e StyleEntry) Layered() *kubai.Icon {
	if e.layered != nil {
		return e.layered.Icon()
	}
	return nil
}

// TwoTone returns the icon as a *duotone.Icon, or nil when the entry is of another style.
func (e StyleEntry) TwoTone() *duotone.Icon {
	if e.twoTone != nil {
		return e.twoTone.Icon()
	}
	return nil
}

// Line returns the icon as a *line.Icon, or nil when the entry is of another style.
func (e StyleEntry) Line() *line.Icon {
	if e.lineIcon != nil {
		return e.lineIcon.Icon()
	}
	return nil
}

// Browse returns the icons of a style in name order, as one type whatever the style, for a
// gallery that switches between them.
func Browse(s Style) []StyleEntry {
	switch s {
	case TwoTone:
		out := make([]StyleEntry, len(Duotone))
		for i := range Duotone {
			d := &Duotone[i]
			out[i] = StyleEntry{Style: TwoTone, Name: d.Name, Zh: d.Zh, Base: d.Name, GoName: d.GoName, twoTone: d}
		}
		return out
	case LineStyle:
		out := make([]StyleEntry, len(Line))
		for i := range Line {
			l := &Line[i]
			out[i] = StyleEntry{Style: LineStyle, Name: l.Name, Zh: l.Zh, Base: l.Name, Category: l.Category, GoName: l.GoName, lineIcon: l}
		}
		return out
	}
	out := make([]StyleEntry, len(Entries))
	for i := range Entries {
		e := &Entries[i]
		out[i] = StyleEntry{Style: Layered, Name: e.Name, Zh: e.Zh, Base: e.Base, Category: e.Category, GoName: e.GoName, layered: e}
	}
	return out
}

// A Found is one icon of any style: the style it belongs to, its upstream name and its Chinese
// name, and the icon itself as the style's own type.
type Found struct {
	Style Style
	Name  string
	Zh    string
	// Layered, TwoToneIcon and LineIcon hold the icon in its style's type; only the one the
	// style names is set.
	Layered     *kubai.Icon
	TwoToneIcon *duotone.Icon
	LineIcon    *line.Icon
}

// Lookup returns the icons named name in every style that has one, in the order of Styles.
// Names are upstream's ids, such as "folder-plus"; an icon need not exist in every style.
func Lookup(name string) []Found {
	var out []Found
	if e := layeredByName[name]; e != nil {
		out = append(out, Found{Style: Layered, Name: e.Name, Zh: e.Zh, Layered: e.Icon()})
	}
	if e := duotoneByName[name]; e != nil {
		out = append(out, Found{Style: TwoTone, Name: e.Name, Zh: e.Zh, TwoToneIcon: e.Icon()})
	}
	if e := lineByName[name]; e != nil {
		out = append(out, Found{Style: LineStyle, Name: e.Name, Zh: e.Zh, LineIcon: e.Icon()})
	}
	return out
}

// Names returns the upstream ids of every icon of a style, in name order.
func Names(s Style) []string {
	switch s {
	case TwoTone:
		return duotoneNames
	case LineStyle:
		return lineNames
	}
	return layeredNames
}

var (
	layeredByName map[string]*Entry
	duotoneByName map[string]*DuotoneEntry
	lineByName    map[string]*LineEntry
	layeredNames  []string
	duotoneNames  []string
	lineNames     []string
)

func init() {
	layeredByName = make(map[string]*Entry, len(Entries))
	for i := range Entries {
		layeredByName[Entries[i].Name] = &Entries[i]
		layeredNames = append(layeredNames, Entries[i].Name)
	}
	duotoneByName = make(map[string]*DuotoneEntry, len(Duotone))
	for i := range Duotone {
		duotoneByName[Duotone[i].Name] = &Duotone[i]
		duotoneNames = append(duotoneNames, Duotone[i].Name)
	}
	lineByName = make(map[string]*LineEntry, len(Line))
	for i := range Line {
		lineByName[Line[i].Name] = &Line[i]
		lineNames = append(lineNames, Line[i].Name)
	}
}

// Counts returns how many icons each style has.
func Counts() map[Style]int {
	return map[Style]int{
		Layered:   len(Entries),
		TwoTone:   len(Duotone),
		LineStyle: len(Line),
	}
}

// Total returns how many icons the three styles hold together.
func Total() int { return len(Entries) + len(Duotone) + len(Line) }
