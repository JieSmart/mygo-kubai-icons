package main

import (
	"fmt"
	"time"

	"github.com/JieSmart/mygo-kubai-icons/all"
	"github.com/egoist/mygo/ui"
)

// The preview's loop holds its hover pose from demoIn to demoOut in each demoPeriod, at rest
// otherwise; kubai.Motion takes 460 ms each way, so each pose holds a moment.
const (
	demoIn     = 700 * time.Millisecond
	demoOut    = 1900 * time.Millisecond
	demoPeriod = 2800 * time.Millisecond
	pulseFor   = 1100 * time.Millisecond // how long a just-chosen icon holds its hover pose in the grid
)

// The grid's tour: every tourStep the next icon in view plays its hover for tourHold, left to
// right and row by row, so that the page moves before anyone hovers it, two or three icons at a
// time rather than all of them.
const (
	tourStep = 500 * time.Millisecond
	tourHold = 1200 * time.Millisecond
)

// stage plays icons of its own, on top of the pointer: the preview's loop, the icon just chosen
// and the tour of the grid. Its states are signals, so the cards that read them follow without
// the view running again.
type stage struct {
	demo   *ui.Signal[bool]   // the preview shows its hover pose
	pulse  *ui.Signal[string] // the icon just chosen in the grid
	tour   *ui.Signal[string] // the icon the tour plays, "" for none
	inView map[string]ui.Reader[bool]
	at     int // the place of the tour's last icon in the grid
}

func newStage() *stage {
	return &stage{
		demo:   ui.NewSignal(false),
		pulse:  ui.NewSignal(""),
		tour:   ui.NewSignal(""),
		inView: map[string]ui.Reader[bool]{},
		at:     -1,
	}
}

// beat reports whether name plays on its own, which a card adds to the pointer's hover: the
// icon just chosen, the one the tour plays, or every icon while hoverAll holds them.
func (g *gallery) beat(name string) bool {
	return g.hoverAll || g.st.pulse.Peek() == name || g.st.tour.Peek() == name
}

// pulseIcon plays name once for pulseFor, as a tap on a touch screen shows the motion the
// pointer would.
func (g *gallery) pulseIcon(name string) {
	c := ui.Current()
	g.st.pulse.Set(name)
	c.After(pulseFor, func() {
		if g.st.pulse.Peek() == name {
			g.st.pulse.Set("")
		}
	})
}

// watchPulse plays the icon chosen in the grid once, whatever chose it.
func (g *gallery) watchPulse() {
	ui.Watch(func() string { return g.selected.Get() }, func(name, _ string) {
		if name != "" {
			g.pulseIcon(name)
		}
	})
}

// playPreview moves the preview on its own while nothing hovers it: at rest, then the hover pose
// from demoIn to demoOut, every demoPeriod. It starts over for each icon, and does not run while
// the system asks for less motion, where the pointer plays the icon.
func (g *gallery) playPreview() {
	ui.WatchFunc(func() string {
		return fmt.Sprintf("%v\x00%s", ui.Current().Preferences().ReduceMotion, g.selected.Get())
	}, func(_, _ string) {
		g.st.demo.Set(false)
		if g.selected.Peek() == "" || ui.Current().Preferences().ReduceMotion {
			return
		}
		stopped := false
		ui.OnCleanup(func() { stopped = true })
		var cycle func()
		cycle = func() {
			if stopped {
				return
			}
			c := ui.Current()
			g.st.demo.Set(false)
			c.After(demoIn, func() {
				if stopped {
					return
				}
				g.st.demo.Set(true)
				c.After(demoOut-demoIn, func() {
					if stopped {
						return
					}
					g.st.demo.Set(false)
					c.After(demoPeriod-demoOut, cycle)
				})
			})
		}
		cycle()
	}, nil)
}

// tourIcons walks the grid's tour. It stops while the system asks for less motion, and starts
// again as that ends, so that a window at rest asks for no frames.
func (g *gallery) tourIcons() {
	stopped := false
	ui.OnCleanup(func() { stopped = true })
	var tick func()
	tick = func() {
		if stopped {
			return
		}
		c := ui.Current()
		entries := g.filtered()
		if next := g.nextInView(entries); next >= 0 {
			name := entries[next].Name
			g.st.at = next
			g.st.tour.Set(name)
			c.After(tourHold, func() {
				if !stopped && g.st.tour.Peek() == name {
					g.st.tour.Set("")
				}
			})
		}
		c.After(tourStep, tick)
	}
	// It runs only while the window moves: the tour stops with less motion and with every icon
	// held hovered, and starts again as either ends.
	ui.Watch(func() bool {
		return ui.Current().Preferences().ReduceMotion || g.hoverAll
	}, func(still, _ bool) {
		g.st.tour.Set("")
		g.st.at = -1
		if !still {
			tick()
		}
	})
}

// nextInView is the place of the next icon of the tour: the first in view after the one it played
// last, or the first in view once it has played them all.
func (g *gallery) nextInView(entries []all.StyleEntry) int {
	shown := func(i int) bool {
		r := g.st.inView[entries[i].Name]
		return r != nil && r.Peek()
	}
	for i := g.st.at + 1; i < len(entries); i++ {
		if shown(i) {
			return i
		}
	}
	for i := range entries {
		if shown(i) {
			return i
		}
	}
	return -1
}

// trackInView keeps whether an icon's card shows, which the tour walks.
func (g *gallery) trackInView(name string, r ui.Reader[bool]) {
	g.st.inView[name] = r
}
