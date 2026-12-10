package duotone

import (
	"sync"
	"time"

	"github.com/yldm-tech/mygo-kubai-icons/internal/anim"
)

// The generated data. An icon is packed into one deflated, base64-encoded JSON blob
// (gen/duotone.mjs): its templates and the keyframes of its hover motion.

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
			name:      name,
			duration:  time.Duration(d.Duration * float64(time.Millisecond)),
			templates: d.Templates,
			tracks:    d.Tracks,
		}
	})
	return f.iconed
}

type iconData struct {
	ViewBox   string          `json:"viewBox"`
	Duration  float64         `json:"duration"`
	Templates []anim.Template `json:"templates"`
	Tracks    []anim.Track    `json:"tracks"`
}
