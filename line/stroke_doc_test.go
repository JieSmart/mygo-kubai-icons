package line

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestStrokeIsNotThreeSteps pins the claim the docs now make: every width between 1 and 3
// draws its own line, so each covers more pixels than the next thinner one. It would fail if
// the stroke went back to snapping to the 1.5, 2 and 2.5 shapes, which is the reading the
// docs used to invite.
func TestStrokeIsNotThreeSteps(t *testing.T) {
	ic := Settings()
	widths := []float32{1, 1.25, 1.5, 1.75, 2, 2.25, 2.5, 2.75, 3}
	last := 0
	for _, s := range widths {
		n := opaque(ic.SVG(Options{Color: DefaultColor, Stroke: s}, false).Image(160, 160, nil))
		if n <= last {
			t.Fatalf("stroke %v covers %d pixels, no more than %v's %d: widths collapsed onto steps", s, n, s-0.25, last)
		}
		last = n
	}
}

// TestGeometrySnapshotsAreThree pins the other half of the claim: the shapes really do come in
// three snapshots, so the docs say why a width between them looks so close to its neighbour.
func TestGeometrySnapshotsAreThree(t *testing.T) {
	ic := Heart()
	if len(ic.Widths()) != 3 {
		t.Fatalf("%d geometry snapshots, docs say three", len(ic.Widths()))
	}
	want := []float32{1.5, 2, 2.5}
	for i, w := range ic.Widths() {
		if w != want[i] {
			t.Fatalf("snapshot %d is %v, want %v", i, w, want[i])
		}
	}
	var _ = style.Color{}
}
