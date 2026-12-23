// Package duotone is the two-tone style (双色面性) of Kubai Icons for MyGo native UI: solid
// icons on a 16 grid, a light body with accents in the primary colour, moving on hover.
//
// Each icon is a function returning a shared *Icon; View shows it:
//
//	ui.Row(c).Gap(8).Children(func() {
//		duotone.Folder().View(c, duotone.Options{Size: 24})
//		ui.Text(c, "Documents")
//	})
//
// The icons are generated from kubai087/kubai-icons (MIT) by gen/duotone.mjs, which renders
// every icon's markup with upstream's own code and samples its motion into keyframes. Unused
// icons are left out of the executable.
package duotone

import (
	"image/color"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/JieSmart/mygo-kubai-icons/internal/anim"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ViewBox is the canvas the style is drawn on: 16 units square.
const ViewBox = 16

// Options says how View shows an icon. The zero value is a 24 DIP icon in the default blue
// that moves when the pointer is over it.
type Options struct {
	// Size is the side of the icon's canvas in DIPs; 24 when 0.
	Size float32
	// Color is the icon's primary colour, currentColor upstream; DefaultColor when zero.
	Color style.Color
	// Light replaces the light tone, the primary at 40% over white upstream; unset keeps that.
	Light style.Color
	// Hovered drives the hover motion from the app, so that a parent such as a button can play
	// it. Nil follows the pointer over the icon itself.
	Hovered ui.Reader[bool]
	// Still keeps the icon at rest whatever the pointer does; Hovered still moves it.
	Still bool
	// Label names the icon for assistive technology; without one it is a decoration.
	Label string
}

// DefaultColor is the primary icons take when Options.Color is unset.
var DefaultColor = style.Hex("#5393FF")

// In and Back are the curves of the hover motion, upstream's cubic-bezier(.34, 1.56, .64, 1)
// with its slight overshoot, and of the way back, cubic-bezier(.33, 1, .68, 1).
var (
	In   = ui.CubicBezier(0.34, 1.56, 0.64, 1)
	Back = ui.CubicBezier(0.33, 1, 0.68, 1)
)

// Icon is one icon. Icon functions return the same *Icon each time; it is safe to use from
// any goroutine.
type Icon struct {
	name      string
	duration  time.Duration
	templates []anim.Template
	tracks    []anim.Track

	mu      sync.Mutex
	frames  map[frameKey]*ui.SVG
	fills   map[fillKey]*filled
	bitmaps map[bitmapKey]*ui.Bitmap
	last    *ui.Bitmap
}

// Name is the icon's upstream id, such as "folder".
func (ic *Icon) Name() string { return ic.name }

// Duration is how long the icon's hover motion runs.
func (ic *Icon) Duration() time.Duration { return ic.duration }

type frameKey struct {
	c, l uint32
	v    uint16
}

type fillKey struct{ c, l uint32 }

type bitmapKey struct {
	c, l uint32
	v    uint16
	px   int
}

// filled is the icon's markup with its colours resolved for one accent pair: the templates
// whose slots the runtime fills, and the markup of each at rest.
type filled struct {
	tp    []anim.Template
	rests []string
}

const cacheMax = 256

// The colour tokens duoMarkup writes, which filled resolves: the primary as currentColor, the
// badge's variable, and the light tone as a color-mix() MyGo's SVG does not resolve.
const (
	tokLight = "var(--kd-b,color-mix(in srgb,currentColor 40%,#fff))"
	tokBadge = "var(--ki-b, currentColor)"
	tokPrim  = "currentColor"
)

func pack(c style.Color) uint32 {
	return uint32(c.R)<<24 | uint32(c.G)<<16 | uint32(c.B)<<8 | uint32(c.A)
}

// filled returns the icon's templates with every colour token replaced by a colour, resolved
// once per accent pair.
func (ic *Icon) filled(c, l style.Color) *filled {
	k := fillKey{pack(c), pack(l)}
	ic.mu.Lock()
	f := ic.fills[k]
	ic.mu.Unlock()
	if f != nil {
		return f
	}
	if !l.IsSet() {
		// color-mix(in srgb, currentColor 40%, #fff): 40 parts primary, 60 white.
		l = c.Mix(style.Hex("#FFFFFF"), 0.6)
	}
	prim, light, badge := hexOf(c), hexOf(l), hexOf(c)
	f = &filled{tp: make([]anim.Template, len(ic.templates)), rests: make([]string, len(ic.templates))}
	for i, t := range ic.templates {
		text := make([]string, len(t.Text))
		for j, s := range t.Text {
			text[j] = resolve(s, prim, light, badge)
		}
		f.tp[i] = anim.Template{Text: text, Refs: t.Refs}
		f.rests[i] = f.tp[i].Render(make([]float64, len(t.Refs)))
	}
	ic.mu.Lock()
	if ic.fills == nil || len(ic.fills) >= cacheMax {
		ic.fills = make(map[fillKey]*filled)
	}
	ic.fills[k] = f
	ic.mu.Unlock()
	return f
}

// resolve replaces the colour tokens of one piece of markup with colours.
func resolve(s, prim, light, badge string) string {
	if s == "" || !containsAny(s, tokLight, tokBadge, tokPrim) {
		return s
	}
	s = replace(s, tokLight, light)
	s = replace(s, tokBadge, badge)
	// currentColor goes last: the tokens above hold it inside them.
	return replace(s, tokPrim, prim)
}

// frame returns the SVG of the icon at hover progress v, in the colours of c and l.
func (ic *Icon) frame(c, l style.Color, v float64) *ui.SVG {
	k := frameKey{pack(c), pack(l), uint16(v*1024 + 0.5)}
	ic.mu.Lock()
	s := ic.frames[k]
	ic.mu.Unlock()
	if s != nil {
		return s
	}
	v = float64(k.v) / 1024
	f := ic.filled(c, l)
	inner := f.rests[0]
	if len(ic.tracks) > 0 {
		p := ic.tracks[0].At(v)
		inner = f.tp[p.T].Render(p.Slots)
	}
	s = ui.MustParseSVG([]byte(svgHead + inner + "</svg>"))
	ic.mu.Lock()
	if ic.frames == nil || len(ic.frames) >= cacheMax {
		ic.frames = make(map[frameKey]*ui.SVG)
	}
	ic.frames[k] = s
	ic.mu.Unlock()
	return s
}

const svgHead = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16" fill="none">`

// bitmapMax bounds the bitmaps an icon keeps: the frames of a motion at the sizes shown.
const bitmapMax = 96

// bitmap returns the icon drawn at a moment of its motion, px device pixels square.
func (ic *Icon) bitmap(c, l style.Color, v float64, px int) *ui.Bitmap {
	k := bitmapKey{pack(c), pack(l), uint16(v*1024 + 0.5), px}
	ic.mu.Lock()
	b := ic.bitmaps[k]
	ic.mu.Unlock()
	if b != nil {
		return b
	}
	var cur color.Color = color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
	b = ui.NewBitmap(ic.frame(c, l, v).Image(px, px, cur))
	ic.mu.Lock()
	if ic.bitmaps == nil || len(ic.bitmaps) >= bitmapMax {
		ic.bitmaps = make(map[bitmapKey]*ui.Bitmap)
	}
	ic.bitmaps[k] = b
	ic.mu.Unlock()
	return b
}

// SVG returns the icon as an SVG in its own colours, at rest or at the end of its hover: for
// ui.Image, a menu or a tray icon.
func (ic *Icon) SVG(o Options, hovered bool) *ui.SVG {
	c := o.Color
	if !c.IsSet() {
		c = DefaultColor
	}
	v := 0.0
	if hovered {
		v = 1
	}
	return ic.frame(c, o.Light, v)
}

// View shows the icon, o.Size DIPs square, moving on hover. The motion lives in the element, so
// the view runs once: give ic its own icon where icons come and go, as a ui.For row does.
func (ic *Icon) View(o Options) ui.Element {
	size := o.Size
	if size <= 0 {
		size = 24
	}
	box := ui.Box().Style(style.Width(size), style.Height(size))
	if o.Label != "" {
		box = box.Label(o.Label)
	}
	pointed := ui.NewSignal(false)
	if !o.Still && o.Hovered == nil {
		box = box.OnHover(pointed.Set)
	}
	hovered := o.Hovered
	if hovered == nil {
		hovered = pointed
	}
	c := ui.Current()
	v := newMotion(false, c.Now(), ic.duration)
	ui.Effect(func() {
		v.toward(hovered.Get(), c.Now(), c.Preferences().ReduceMotion)
		box.Repaint()
	})
	col := o.Color
	if !col.IsSet() {
		col = DefaultColor
	}
	return box.Draw(ic.painter(col, o.Light, v))
}

// motion is a value going along the icon's duration to 0 or 1, which the painter reads at the
// time of the frame it paints.
type motion struct {
	from, to float64
	start    time.Time
	self     time.Duration // the icon's own duration, going in
}

func newMotion(on bool, now time.Time, self time.Duration) *motion {
	v := motion{from: b2f(on), to: b2f(on), start: now, self: self}
	return &v
}

// toward heads for to from where the value is now; still, as when the system asks for less
// motion, puts it there at once.
func (m *motion) toward(on bool, now time.Time, still bool) {
	switch t := b2f(on); {
	case still:
		m.from, m.to, m.start = t, t, now
	case t != m.to:
		m.from, m.to, m.start = m.at(now), t, now
	}
}

func (m *motion) at(now time.Time) float64 {
	v, _ := m.At(now)
	return v
}

// At returns the value at now, and whether it is still on its way. Going in takes the icon's own
// duration with its overshoot; coming back runs faster and without one.
func (m *motion) At(now time.Time) (float64, bool) {
	d, e := m.duration(), Back
	if m.to > 0 {
		e = In
	}
	if m.from == m.to || d <= 0 {
		return m.to, false
	}
	t := float32(now.Sub(m.start)) / float32(d)
	if t >= 1 {
		return m.to, false
	}
	return m.from + (m.to-m.from)*float64(e(max(t, 0))), true
}

// backDuration is how long the way back to rest runs, upstream's 360 ms.
const backDuration = 360 * time.Millisecond

func (m *motion) duration() time.Duration {
	if m.to == 0 {
		return backDuration
	}
	return m.self
}

// painter draws the icon over the box it is given, at the display's resolution.
func (ic *Icon) painter(c, l style.Color, hover *motion) func(*ui.Painter, ui.Rect) {
	return func(pt *ui.Painter, r ui.Rect) {
		v, moving := hover.At(pt.Now())
		if moving {
			pt.AnimationFrame()
			v = math.Round(v*64) / 64
		}
		px := int(math.Ceil(float64(r.W * pt.Scale())))
		b := ic.bitmap(c, l, v, px)
		pt.Image(b, r, ui.Contain)
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// hexOf writes a colour as the #rrggbb an SVG takes.
func hexOf(c style.Color) string {
	var b [7]byte
	b[0] = '#'
	const digits = "0123456789ABCDEF"
	for i, v := range [3]uint8{c.R, c.G, c.B} {
		b[1+2*i] = digits[v>>4]
		b[2+2*i] = digits[v&0xF]
	}
	return string(b[:])
}

// replace replaces every occurrence of old in s with new. It is strings.ReplaceAll, and keeps
// the token text out of this file's markup where a literal would read as one.
func replace(s, old, new string) string { return strings.ReplaceAll(s, old, new) }

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// String returns the icon's name.
func (ic *Icon) String() string { return "duotone." + strconv.Quote(ic.name) }
