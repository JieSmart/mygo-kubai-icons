package main

import (
	"fmt"
	"strings"

	"github.com/JieSmart/mygo-kubai-icons/all"
	"github.com/JieSmart/mygo-kubai-icons/duotone"
	"github.com/JieSmart/mygo-kubai-icons/kubai"
	"github.com/JieSmart/mygo-kubai-icons/line"
	"github.com/egoist/mygo/ui"
)

// The gallery browses all three styles through one code path: the same search, the same grid,
// the same details. What differs between them is only how an icon is drawn and what the code
// that draws it looks like, which this file holds.

// draw shows one icon at size, at the end of its hover when hovered drives it from a parent, or
// following its own pointer when hovered is nil.
func (g *gallery) draw(e all.StyleEntry, size float32, hovered ui.Reader[bool]) ui.Element {
	col := accents[g.accent.Peek()].color
	switch e.Style {
	case all.TwoTone:
		return e.TwoTone().View(duotone.Options{Size: size, Color: col, Hovered: hovered})
	case all.LineStyle:
		return e.Line().View(line.Options{Size: size, Color: col, Variant: line.Variant(g.lineVar.Peek()), Stroke: float32(g.stroke.Peek()), Hovered: hovered})
	default:
		return e.Layered().View(kubai.Options{Size: size, Color: col, Variant: kubai.Variant(g.variant.Peek()), SemanticBadge: true, Hovered: hovered})
	}
}

// drawActive is draw for an icon a click toggles, which only the layered set has.
func (g *gallery) drawActive(e all.StyleEntry, size float32, hovered ui.Reader[bool]) ui.Element {
	if e.Style != all.Layered {
		return g.draw(e, size, hovered)
	}
	return e.Layered().View(kubai.Options{
		Size: size, Color: accents[g.accent.Peek()].color, Variant: kubai.Variant(g.variant.Peek()),
		SemanticBadge: true, Hovered: hovered, Active: g.active,
	})
}

// taps reports whether a click toggles the icon, which only the layered set has.
func (g *gallery) taps(e all.StyleEntry) bool {
	ic := e.Layered()
	return ic != nil && ic.Tap()
}

// isBase reports whether the entry is a base icon rather than a composite of one. Only the
// layered set has composites; the other two styles have none.
func isBase(e all.StyleEntry) bool { return e.Name == e.Base }

// needsCategory reports whether the style names categories at all. The two-tone set does not,
// so the sidebar hides the category list for it.
func needsCategory(s all.Style) bool { return s != all.TwoTone }

// packageName is the import name of the style's package, as the code the details show uses it.
func packageName(s all.Style) string {
	switch s {
	case all.TwoTone:
		return "duotone"
	case all.LineStyle:
		return "line"
	}
	return "kubai"
}

// styleLabel is the style's name as the toolbar's switch shows it.
func (w words) styleLabel(s all.Style) string {
	switch s {
	case all.TwoTone:
		return w.styleTwoTone
	case all.LineStyle:
		return w.styleLine
	}
	return w.styleLayered
}

// code is the Go call that shows the icon with the toolbar's settings, leaving out the defaults
// of its style.
func (g *gallery) code(e all.StyleEntry) string {
	pkg := packageName(e.Style)
	accent, variant, lineVar, stroke := g.accent.Peek(), g.variant.Peek(), g.lineVar.Peek(), g.stroke.Peek()
	size, active := g.size.Peek(), g.active.Peek()
	var opts []string
	if size != 24 {
		opts = append(opts, fmt.Sprintf("Size: %.0f", size))
	}
	if accent != 0 {
		c := accents[accent].color
		opts = append(opts, fmt.Sprintf(`Color: s.Hex("#%02X%02X%02X")`, c.R, c.G, c.B))
	}
	switch e.Style {
	case all.LineStyle:
		if lineVar != 0 {
			opts = append(opts, fmt.Sprintf("Variant: line.%s", lineVariantName(lineVar)))
		}
		// The runtime keeps the width chosen, taking it as given above 0; its geometry is the
		// nearest of 1.5, 2 and 2.5.
		if stroke != 2 {
			opts = append(opts, fmt.Sprintf("Stroke: %.4g", stroke))
		}
	case all.TwoTone:
		// The two-tone style has no look beyond its colours, which are already covered.
	default:
		if variant == 1 {
			opts = append(opts, "Variant: kubai.Soft")
		}
		if ic := e.Layered(); ic != nil {
			if ic.Tone() != "" {
				opts = append(opts, "SemanticBadge: true")
			}
			if ic.Tap() && active {
				opts = append(opts, "Active: on")
			}
		}
	}
	call := fmt.Sprintf("%s.%s()", pkg, e.GoName)
	if len(opts) == 0 {
		return fmt.Sprintf("%s.\n\tView(%s.Options{})", call, pkg)
	}
	// The call breaks after the icon so that each line fits the panel, whatever the icon's name.
	return fmt.Sprintf("%s.\n\tView(%s.Options{\n\t\t%s,\n\t})", call, pkg, strings.Join(opts, ",\n\t\t"))
}

// lineVariantName is the constant of a line variant in package line.
func lineVariantName(v int) string {
	switch line.Variant(v) {
	case line.Duo:
		return "Duo"
	case line.Fill:
		return "Fill"
	case line.Tint:
		return "Tint"
	}
	return "Outline"
}
