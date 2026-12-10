package duotone

// Exports for the tests: the markup the icon writes at a point of its motion, so that the
// tests can compare it with what upstream's duoPose gives.

import (
	"github.com/egoist/mygo/ui"
	"github.com/yldm-tech/mygo-kubai-icons/internal/anim"
)

// MarkupAt returns the icon's markup at hover progress v in the default colours.
func (ic *Icon) MarkupAt(v float64) string {
	f := ic.filled(DefaultColor, ui.Color{})
	if len(ic.tracks) == 0 {
		return f.rests[0]
	}
	p := ic.tracks[0].At(v)
	return f.tp[p.T].Render(p.Slots)
}

// Templates returns the icon's templates, for the tests to read.
func (ic *Icon) Templates() []anim.Template { return ic.templates }
