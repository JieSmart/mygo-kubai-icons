package line

// Exports for the tests.

import (
	"github.com/JieSmart/mygo-kubai-icons/internal/anim"
	s "github.com/egoist/mygo/style"
)

// MarkupAt returns the icon's markup at hover progress v for the given options.
func (ic *Icon) MarkupAt(o Options, v float64) string {
	f := ic.filled(o)
	mot := ic.motionOf(ic.width(o.Stroke), int(o.Variant))
	if mot == nil {
		return f.markup
	}
	tr := anim.Track{Keys: mot.Keys}
	p := tr.At(v)
	return bend(f.markup, mot.Templates[p.T].Render(p.Slots))
}

// Widths returns the stroke widths the icon comes in.
func (ic *Icon) Widths() []float32 { return ic.widths }

// DefaultOptions is the options MarkupAt uses when the tests give none.
func DefaultOptions() Options { return Options{Color: s.Hex("#5393FF")} }

// The tokens resolve leaves, for the tests to check the colours a variant gives.
func Tokens() (light, fill, badge, prim string) { return tokLight, tokFill, tokBadge, tokPrim }
