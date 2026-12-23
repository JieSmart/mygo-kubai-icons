// Package line is the line style (线性) of Kubai Icons for MyGo native UI: line icons on a 24
// grid after SF Symbols, moving on hover with the springs their meaning asks for.
//
// Each icon is a function returning a shared *Icon; View shows it:
//
//	ui.Row(c).Gap(8).Children(func() {
//		line.Folder().View(c, line.Options{Size: 24})
//		ui.Text(c, "Documents")
//	})
//
// A line icon's geometry depends on its stroke, so upstream keeps the shapes at strokes 1.5, 2
// and 2.5; the stroke itself is drawn at the width asked for, and a width between the snapshots
// uses the nearest shape with the stroke at the width given. Four variants share one motion: Outline in
// one colour, Duo with inner parts in a light tone, Fill with closed shapes filled, and Tint
// with dark lines over light areas.
//
// The icons are generated from kubai087/kubai-icons (MIT) by gen/line.mjs, which plays each
// icon's motion with upstream's own code and samples the markup into keyframes. Unused icons
// are left out of the executable.
package line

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

// ViewBox is the canvas the style is drawn on: 24 units square.
const ViewBox = 24

// Variant is the look of a line icon.
type Variant uint8

const (
	// Outline draws the lines in one colour.
	Outline Variant = iota
	// Duo draws inner and key parts in a light tone, under the dark lines.
	Duo
	// Fill fills closed shapes and knocks details out of them.
	Fill
	// Tint draws dark lines over areas filled in a light tone.
	Tint
)

// Name is the variant's id as upstream names it, such as "line-duo".
func (v Variant) Name() string {
	switch v {
	case Duo:
		return "line-duo"
	case Fill:
		return "fill"
	case Tint:
		return "solid-tint"
	}
	return "outline"
}

// Options says how View shows an icon. The zero value is a 24 DIP outline icon in the default
// blue that moves when the pointer is over it.
type Options struct {
	// Size is the side of the icon's canvas in DIPs; 24 when 0.
	Size float32
	// Color is the lines' colour, currentColor upstream; DefaultColor when zero.
	Color style.Color
	// Variant is the look, Outline by default.
	Variant Variant
	// Stroke is the line width in canvas units, any width above 0, 2 by default; the line is
	// drawn at the width asked for, not snapped to a set of steps. Upstream keeps the shapes at
	// 1.5, 2 and 2.5, so a width between them uses the nearest shape with the stroke at the
	// width given.
	Stroke float32
	// Light replaces the light tone of Duo and Tint, the lines' colour mixed 42% toward white
	// upstream; unset keeps that.
	Light style.Color
	// Fill replaces the area colour of Fill and Tint, the lines' colour mixed 20% toward white
	// upstream; unset keeps that.
	Fill style.Color
	// Background is what Light and Fill are mixed toward; white when zero.
	Background style.Color
	// Hovered drives the hover motion from the app, so that a parent such as a button can play
	// it. Nil follows the pointer over the icon itself.
	Hovered ui.Reader[bool]
	// Still keeps the icon at rest whatever the pointer does; Hovered still moves it.
	Still bool
	// Label names the icon for assistive technology; without one it is a decoration.
	Label string
}

// DefaultColor is the colour icons take when Options.Color is unset.
var DefaultColor = style.Hex("#5393FF")

// Icon is one icon. Icon functions return the same *Icon each time; it is safe to use from
// any goroutine.
type Icon struct {
	name     string
	length   time.Duration
	loops    bool
	widths   []float32
	variants []string
	marks    [][]string       // the markup at rest, by width and variant
	coefs    [][][][2]float64 // how each stroke-width occurrence follows the stroke
	combos   [][]widthMotion  // the motion of each width and variant

	mu      sync.Mutex
	frames  map[frameKey]*ui.SVG
	fills   map[fillKey]*filled
	bitmaps map[bitmapKey]*ui.Bitmap
}

// Name is the icon's upstream id, such as "book".
func (ic *Icon) Name() string { return ic.name }

// Duration is how long the icon's hover motion runs.
func (ic *Icon) Duration() time.Duration { return ic.length }

// Loops reports whether the motion loops while the pointer is over the icon.
func (ic *Icon) Loops() bool { return ic.loops }

type frameKey struct {
	c, l, f uint32
	variant uint8
	stroke  uint16 // the width asked for, in hundredths
	v       uint16
}

type fillKey struct {
	c, l, f uint32
	variant uint8
	width   uint8
}

type bitmapKey struct {
	frameKey
	px int
}

// filled is one markup with the colours of its style resolved, and the colours to resolve
// them with, for the markup a motion's templates write.
type filled struct {
	markup string
	prim   string
	light  string
	fill   string
	badge  string
}

// resolve replaces the colour tokens of a markup written from the motion's templates.
func (f *filled) resolve(s string) string { return resolve(s, f.prim, f.light, f.fill, f.badge) }

// motionOf returns the motion of a width and variant, or nil when that combination does not
// move or does not exist.
func (ic *Icon) motionOf(w, v int) *widthMotion {
	if w < 0 || w >= len(ic.combos) || v < 0 || v >= len(ic.combos[w]) {
		return nil
	}
	mot := &ic.combos[w][v]
	if len(mot.Keys) == 0 {
		return nil
	}
	return mot
}

// width picks the shape the icon is drawn at: the nearest of the widths its geometry comes in.
func (ic *Icon) width(stroke float32) int {
	if stroke <= 0 {
		return 1
	}
	best, bestD := 0, math.Inf(1)
	for i, w := range ic.widths {
		if d := math.Abs(float64(w - stroke)); d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

func pack(c style.Color) uint32 {
	return uint32(c.R)<<24 | uint32(c.G)<<16 | uint32(c.B)<<8 | uint32(c.A)
}

// The colour tokens upstream's line markup writes, which filled resolves: the lines as
// currentColor, and the light tone and the area as color-mix() over the background, which
// MyGo's SVG does not resolve.
const (
	tokLight = `var(--kl-light, color-mix(in srgb, currentColor 42%, var(--kl-bg, #FFFFFF)))`
	tokFill  = `var(--kl-fill, color-mix(in srgb, currentColor 20%, var(--kl-bg, #FFFFFF)))`
	tokBadge = `var(--ki-b, currentColor)`
	tokPrim  = "currentColor"
)

func (ic *Icon) filled(o Options) *filled {
	c := o.Color
	if !c.IsSet() {
		c = DefaultColor
	}
	bg := o.Background
	if !bg.IsSet() {
		bg = style.Hex("#FFFFFF")
	}
	light, fill := o.Light, o.Fill
	if !light.IsSet() {
		light = c.Mix(bg, 0.58)
	}
	if !fill.IsSet() {
		fill = c.Mix(bg, 0.8)
	}
	w, v := ic.width(o.Stroke), o.Variant
	k := fillKey{pack(c), pack(light), pack(fill), uint8(v), uint8(w)}
	ic.mu.Lock()
	f := ic.fills[k]
	ic.mu.Unlock()
	if f != nil {
		return f
	}
	m := ""
	if w < len(ic.marks) && int(v) < len(ic.marks[w]) {
		m = ic.marks[w][v]
	}
	primHex, lightHex, fillHex := hexOf(c), hexOf(light), hexOf(fill)
	f = &filled{
		markup: resolve(m, primHex, lightHex, fillHex, primHex),
		prim:   primHex,
		light:  lightHex,
		fill:   fillHex,
		badge:  primHex,
	}
	ic.mu.Lock()
	if ic.fills == nil || len(ic.fills) >= cacheMax {
		ic.fills = make(map[fillKey]*filled)
	}
	ic.fills[k] = f
	ic.mu.Unlock()
	return f
}

const cacheMax = 256

// resolve replaces the colour tokens of one markup with colours.
func resolve(s, prim, light, fill, badge string) string {
	if s == "" {
		return s
	}
	s = strings.ReplaceAll(s, tokLight, light)
	s = strings.ReplaceAll(s, tokFill, fill)
	s = strings.ReplaceAll(s, tokBadge, badge)
	return strings.ReplaceAll(s, tokPrim, prim)
}

// frame returns the SVG of the icon at hover progress v.
func (ic *Icon) frame(o Options, v float64) *ui.SVG {
	c := o.Color
	if !c.IsSet() {
		c = DefaultColor
	}
	bg := o.Background
	if !bg.IsSet() {
		bg = style.Hex("#FFFFFF")
	}
	light, fill := o.Light, o.Fill
	if !light.IsSet() {
		light = c.Mix(bg, 0.58)
	}
	if !fill.IsSet() {
		fill = c.Mix(bg, 0.8)
	}
	w := ic.width(o.Stroke)
	stroke := strokeOf(o.Stroke)
	k := frameKey{pack(c), pack(light), pack(fill), uint8(o.Variant), uint16(stroke*100 + 0.5), uint16(v*1024 + 0.5)}
	ic.mu.Lock()
	s := ic.frames[k]
	ic.mu.Unlock()
	if s != nil {
		return s
	}
	v = float64(k.v) / 1024
	f := ic.filled(o)
	inner := f.markup
	// The motion is written into the markup at rest of the width and variant the icon is drawn
	// in: the shapes it moves, and the way parts nest, are those of that combination.
	if mot := ic.motionOf(w, int(o.Variant)); mot != nil {
		tr := anim.Track{Keys: mot.Keys}
		p := tr.At(v)
		// The templates carry the style's colour tokens, as upstream's markup does; they are
		// resolved here, since the colours depend on the options and not on the motion.
		inner = bend(f.markup, f.resolve(mot.Templates[p.T].Render(p.Slots)))
	}
	// The geometry snapped to the nearest of the three widths, but the stroke is drawn at the
	// width asked for: upstream writes (s + extra) / scale, which is affine in s.
	inner = ic.restroke(inner, w, int(o.Variant), stroke)
	s = ui.MustParseSVG([]byte(svgHead + inner + "</svg>"))
	ic.mu.Lock()
	if ic.frames == nil || len(ic.frames) >= cacheMax {
		ic.frames = make(map[frameKey]*ui.SVG)
	}
	ic.frames[k] = s
	ic.mu.Unlock()
	return s
}

const svgHead = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24" fill="none">`

// bend rewrites the paths of any part the motion scales. MyGo draws no transform over a path's
// coordinates alone, and a part that narrows as a page turns must narrow, not move: the
// runtime scales the path's numbers about the pose's origin, as upstream's scalePath does.
func bend(full, rendered string) string {
	if !strings.Contains(rendered, "data-bend=") {
		return rendered
	}
	return rewriteBent(rendered)
}

// bitmapMax bounds the bitmaps an icon keeps.
const bitmapMax = 96

// bitmap returns the icon drawn at a moment of its motion, px device pixels square.
func (ic *Icon) bitmap(o Options, v float64, px int) *ui.Bitmap {
	c := o.Color
	if !c.IsSet() {
		c = DefaultColor
	}
	bg := o.Background
	if !bg.IsSet() {
		bg = style.Hex("#FFFFFF")
	}
	light, fill := o.Light, o.Fill
	if !light.IsSet() {
		light = c.Mix(bg, 0.58)
	}
	if !fill.IsSet() {
		fill = c.Mix(bg, 0.8)
	}
	k := bitmapKey{frameKey{pack(c), pack(light), pack(fill), uint8(o.Variant), uint16(strokeOf(o.Stroke)*100 + 0.5), uint16(v*1024 + 0.5)}, px}
	ic.mu.Lock()
	b := ic.bitmaps[k]
	ic.mu.Unlock()
	if b != nil {
		return b
	}
	var cur color.Color = color.NRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
	b = ui.NewBitmap(ic.frame(o, v).Image(px, px, cur))
	ic.mu.Lock()
	if ic.bitmaps == nil || len(ic.bitmaps) >= bitmapMax {
		ic.bitmaps = make(map[bitmapKey]*ui.Bitmap)
	}
	ic.bitmaps[k] = b
	ic.mu.Unlock()
	return b
}

// SVG returns the icon as an SVG in its own colours, at rest or at the end of its hover.
func (ic *Icon) SVG(o Options, hovered bool) *ui.SVG {
	v := 0.0
	if hovered {
		v = 1
	}
	return ic.frame(o, v)
}

// View shows the icon, o.Size DIPs square, moving on hover.
func (ic *Icon) View(o Options) ui.Element {
	c := ui.Current()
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
	d := ic.length
	if d <= 0 {
		d = 400 * time.Millisecond
	}
	v := newMotion(false, c.Now(), d)
	ui.Effect(func() {
		v.toward(hovered.Get(), c.Now(), c.Preferences().ReduceMotion)
		box.Repaint()
	})
	return box.Draw(ic.painter(o, v))
}

// motion is a value going along the icon's motion to 0 or 1, which the painter reads at the
// time of the frame it paints.
type motion struct {
	from, to float64
	start    time.Time
	self     time.Duration
}

func newMotion(on bool, now time.Time, self time.Duration) *motion {
	v := motion{from: b2f(on), to: b2f(on), start: now, self: self}
	return &v
}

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

// At returns the value at now, and whether it is still on its way. Coming back to rest runs the
// motion backwards over its own length.
func (m *motion) At(now time.Time) (float64, bool) {
	if m.from == m.to || m.self <= 0 {
		return m.to, false
	}
	t := float32(now.Sub(m.start)) / float32(m.self)
	if t >= 1 {
		return m.to, false
	}
	return m.from + (m.to-m.from)*float64(max(t, 0)), true
}

// painter draws the icon over the box it is given, at the display's resolution.
func (ic *Icon) painter(o Options, hover *motion) func(*ui.Painter, ui.Rect) {
	return func(pt *ui.Painter, r ui.Rect) {
		v, moving := hover.At(pt.Now())
		if moving {
			pt.AnimationFrame()
			v = math.Round(v*64) / 64
		}
		px := int(math.Ceil(float64(r.W * pt.Scale())))
		b := ic.bitmap(o, v, px)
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

// String returns the icon's name.
func (ic *Icon) String() string { return "line." + strconv.Quote(ic.name) }

// Regular is the stroke width the icons are drawn at when Options.Stroke is unset, upstream's
// regular 2.
const Regular float32 = 2

// strokeOf is the width an icon is drawn at: the one asked for, or Regular when unset.
func strokeOf(s float32) float32 {
	if s <= 0 {
		return Regular
	}
	return s
}

// restroke rewrites the stroke-width of a markup from the width its geometry came in to the
// width the icon is drawn at. Upstream writes each width as (s + extra) / scale, affine in s,
// so the coefficients read off the snapshot hold for every s.
func (ic *Icon) restroke(markup string, w, v int, s float32) string {
	if w >= len(ic.coefs) || v >= len(ic.coefs[w]) {
		return markup
	}
	co := ic.coefs[w][v]
	if len(co) == 0 {
		return markup
	}
	// The snapshot is at ic.widths[w]; the markup already carries its widths, so only the
	// occurrences that move with s are rewritten.
	var out []byte
	i, k := 0, 0
	for {
		j := strings.Index(markup[i:], `stroke-width="`)
		if j < 0 {
			out = append(out, markup[i:]...)
			break
		}
		j += i + len(`stroke-width="`)
		out = append(out, markup[i:j]...)
		e := strings.IndexByte(markup[j:], '"')
		if e < 0 {
			out = append(out, markup[j:]...)
			break
		}
		e += j
		if k < len(co) {
			var buf [24]byte
			out = append(out, anim.FormatNum(buf[:0], float64(co[k][0])*float64(s)+float64(co[k][1]))...)
			k++
		} else {
			out = append(out, markup[j:e]...)
		}
		i = e
	}
	if k != len(co) {
		// The markup and the coefficients disagree, which means the generated data is from
		// different releases; parse it as it stands rather than draw a wrong width.
		return markup
	}
	return string(out)
}
