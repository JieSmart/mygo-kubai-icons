package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/JieSmart/mygo-kubai-icons/all"
	"github.com/egoist/mygo/ui"
)

// TestEachStyleBrowsesItsOwnIcons checks that switching the style shows that style's icons and
// nothing of another's, with the two-tone set holding every icon since it has no composites.
func TestEachStyleBrowsesItsOwnIcons(t *testing.T) {
	g := newGallery()
	for _, s := range all.Styles {
		g.style.Set(int(s))
		g.shown = nil
		shown := g.filtered()
		if len(shown) == 0 {
			t.Fatalf("%v: the grid is empty", s)
		}
		if want := all.Counts()[s]; len(shown) > want {
			t.Fatalf("%v: %d icons shown, the style has %d", s, len(shown), want)
		}
		for _, e := range shown {
			if e.Style != s {
				t.Fatalf("%v: the grid holds %s of %v", s, e.Name, e.Style)
			}
		}
	}
}

// TestTwoToneShowsEveryIcon checks that the two-tone set has no composites, so the base-only
// switch leaves all of its icons in the grid.
func TestTwoToneShowsEveryIcon(t *testing.T) {
	g := newGallery()
	g.style.Set(int(all.TwoTone))
	g.shown = nil
	if got, want := len(g.filtered()), all.Counts()[all.TwoTone]; got != want {
		t.Fatalf("two-tone grid holds %d icons, want all %d", got, want)
	}
}

// TestStyleSwitchClearsSelection checks that switching styles drops a choice and a category
// that the new style may not have.
func TestStyleSwitchClearsSelection(t *testing.T) {
	g := newGallery()
	g.category.Set("files")
	g.selected.Set("folder-plus")
	tt := ui.NewTesterWith(g.view, 1280, 820, ui.TesterOptions{})
	tt.SetLocale("en")
	if err := tt.Click(english.styleLine); err != nil {
		t.Fatalf("no style switch: %v", err)
	}
	tt.Advance(50 * time.Millisecond)
	if g.style.Peek() != int(all.LineStyle) {
		t.Fatalf("the style is %d, want line", g.style.Peek())
	}
	if g.category.Peek() != "" || g.selected.Peek() != "" {
		t.Fatalf("switching kept category %q and choice %q", g.category.Peek(), g.selected.Peek())
	}
}

// TestLineStyleRenders checks that a line icon draws in the grid and in the details, its code
// naming package line and the variant and stroke the toolbar sets.
func TestLineStyleRenders(t *testing.T) {
	g := newGallery()
	g.style.Set(int(all.LineStyle))
	g.size.Set(32)
	g.selected.Set("heart")
	g.lineVar.Set(2)
	g.stroke.Set(2.5)
	code := g.code(g.mustChosen(t))
	for _, want := range []string{"line.Heart()", "line.Options{", "Stroke: 2.5"} {
		if !strings.Contains(code, want) {
			t.Fatalf("code has no %q:\n%s", want, code)
		}
	}
	tt := ui.NewTesterWith(g.view, 1280, 820, ui.TesterOptions{})
	tt.SetLocale("en")
	// The grid must have drawn something beyond its background.
	if nonBackground(tt) == 0 {
		t.Fatal("the line style drew nothing")
	}
}

// nonBackground counts the pixels of a frame that differ from its corner's colour.
func nonBackground(tt *ui.Tester) int {
	img := tt.Image()
	b := img.Bounds()
	base := img.At(b.Min.X, b.Min.Y)
	n := 0
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			if img.At(x, y) != base {
				n++
			}
		}
	}
	return n
}

// TestTwoToneCode checks that a two-tone icon's code names package duotone and no variant,
// which the style does not have.
func TestTwoToneCode(t *testing.T) {
	g := newGallery()
	g.style.Set(int(all.TwoTone))
	g.size.Set(32)
	g.selected.Set("folder")
	code := g.code(g.mustChosen(t))
	if !strings.Contains(code, "duotone.Folder()") {
		t.Fatalf("code does not call duotone.Folder:\n%s", code)
	}
	if strings.Contains(code, "Variant") {
		t.Fatalf("the two-tone code names a variant:\n%s", code)
	}
}

// TestFooterCountsTheStyle checks that the footer counts the style being shown, not the whole
// module.
func TestFooterCountsTheStyle(t *testing.T) {
	g := newGallery()
	g.style.Set(int(all.LineStyle))
	g.basesOnly.Set(false)
	tt := ui.NewTesterWith(g.view, 1280, 820, ui.TesterOptions{})
	tt.SetLocale("en")
	want := fmt.Sprintf(english.count, len(g.filtered()), all.Counts()[all.LineStyle])
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), want) {
		t.Fatalf("no %q in the footer; texts: %q", want, tt.Texts())
	}
}

func (g *gallery) mustChosen(t *testing.T) all.StyleEntry {
	t.Helper()
	e, ok := g.chosen()
	if !ok {
		t.Fatalf("%q is not in the %d style", g.selected.Peek(), g.style.Peek())
	}
	return e
}
