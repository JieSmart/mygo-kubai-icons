package line

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	s "github.com/egoist/mygo/style"
)

// opaque counts the pixels an image draws.
func opaque(img image.Image) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0x7fff {
				n++
			}
		}
	}
	return n
}

// TestRestPoseDraws checks the outline draws its lines: a blank icon would mean the markup or
// the width choice broke.
func TestRestPoseDraws(t *testing.T) {
	for _, n := range []string{"heart", "book", "bell", "star", "folder", "settings"} {
		ic := byName(n)
		img := ic.SVG(DefaultOptions(), false).Image(96, 96, nil)
		if c := opaque(img); c < 96*96/20 {
			t.Errorf("%s covers %d of %d pixels", n, c, 96*96)
		}
	}
}

// TestMotionMoves checks the samples reached the markup: a motion's middle differs from rest,
// which a pulse like the heart's beat does even though its end is back at rest.
func TestMotionMoves(t *testing.T) {
	for _, n := range []string{"heart", "bell", "star", "settings"} {
		ic := byName(n)
		o := DefaultOptions()
		rest := ic.SVG(o, false).Image(96, 96, nil)
		mid := ic.frame(o, 0.5).Image(96, 96, nil)
		if sameImage(rest, mid) {
			t.Errorf("%s: the middle of the motion looks the same as rest", n)
		}
	}
}

func sameImage(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	bounds := a.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}

// TestVariantsDiffer checks each variant paints something different: the colour tokens resolve
// to the tones the variant names.
func TestVariantsDiffer(t *testing.T) {
	// A single-layer icon draws the same in Outline and Duo; one with inner parts does not.
	ic := byName("book")
	imgs := make([]*image.RGBA, 4)
	for i, v := range []Variant{Outline, Duo, Fill, Tint} {
		imgs[i] = ic.SVG(Options{Color: s.Hex("#5393FF"), Variant: v}, false).Image(96, 96, nil)
	}
	for i := range imgs {
		for j := i + 1; j < len(imgs); j++ {
			if sameImage(imgs[i], imgs[j]) {
				t.Errorf("variants %v and %v draw the same", Variant(i), Variant(j))
			}
		}
	}
}

// TestStrokesDiffer checks the three widths draw differently: the geometry follows the width.
func TestStrokesDiffer(t *testing.T) {
	ic := Heart()
	a := ic.SVG(Options{Color: DefaultColor, Stroke: 1.5}, false).Image(96, 96, nil)
	b := ic.SVG(Options{Color: DefaultColor, Stroke: 2.5}, false).Image(96, 96, nil)
	if sameImage(a, b) {
		t.Error("strokes 1.5 and 2.5 draw the same")
	}
}

// TestWritePictures writes a PNG of a few icons in every width and variant, for a look at the
// styles: the test only checks it could.
func TestWritePictures(t *testing.T) {
	dir := os.Getenv("KUBAI_PNG")
	if dir == "" {
		t.Skip("set KUBAI_PNG to a directory to write pictures")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"heart", "book", "book-open", "scan-qr"} {
		ic := byName(n)
		for _, v := range []Variant{Outline, Duo, Fill, Tint} {
			for _, hovered := range []bool{false, true} {
				img := ic.SVG(Options{Color: DefaultColor, Variant: v, Size: 96}, hovered).Image(192, 192, nil)
				name := n + "-" + v.Name()
				if hovered {
					name += "-hover"
				}
				if err := writePNG(filepath.Join(dir, name+".png"), img); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
