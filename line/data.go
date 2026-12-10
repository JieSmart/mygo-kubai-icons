package line

import (
	"sync"
	"time"

	"github.com/yldm-tech/mygo-kubai-icons/internal/anim"
)

// The generated data. An icon is packed into one deflated, base64-encoded JSON blob
// (gen/line.mjs): the markup at rest for each width and variant, and its hover motion sampled
// per width, since a path's numbers differ with the stroke.

// family decodes its blob the first time its icon is asked for. A family no icon function
// references is left out of the executable by the linker.
type family struct {
	once   sync.Once
	iconed *Icon
}

func (f *family) icon(data, name string) *Icon {
	f.once.Do(func() {
		var d iconData
		anim.Decode(data, &d)
		f.iconed = &Icon{
			name:     name,
			length:   time.Duration(d.Length * float64(time.Millisecond)),
			loops:    d.Loops,
			widths:   d.Widths,
			variants: d.Variants,
			marks:    d.Marks,
			coefs:    d.Coefs,
			combos:   d.Combos,
		}
	})
	return f.iconed
}

type iconData struct {
	ViewBox  string           `json:"viewBox"`
	Widths   []float32        `json:"widths"`
	Variants []string         `json:"variants"`
	Marks    [][]string       `json:"marks"`
	Coefs    [][][][2]float64 `json:"coefs"` // [width][variant][occurrence]: stroke-width = a*s + b
	Length   float64          `json:"length"`
	Loops    bool             `json:"loops"`
	Combos   [][]widthMotion  `json:"combos"` // [width][variant]
}

// A widthMotion is one combination of width and variant's animation: the templates its
// keyframes write into, and the keys.
type widthMotion struct {
	Templates []anim.Template `json:"templates"`
	Keys      [][]float64     `json:"keys"`
}
