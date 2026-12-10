package line

import (
	"encoding/json"
	"github.com/yldm-tech/mygo-kubai-icons/internal/anim"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

var swRE = regexp.MustCompile(`stroke-width="([^"]*)"`)

// strokeWidths returns every stroke-width the icon's markup carries at progress v and stroke s.
func strokeWidths(t *testing.T, ic *Icon, s float32, v float64, variant Variant) []float64 {
	t.Helper()
	o := Options{Color: DefaultColor, Stroke: s, Variant: variant}
	f := ic.filled(o)
	w := ic.width(s)
	inner := f.markup
	if mot := ic.motionOf(w, int(variant)); mot != nil {
		tr := anim.Track{Keys: mot.Keys}
		p := tr.At(v)
		inner = bend(f.markup, mot.Templates[p.T].Render(p.Slots))
	}
	inner = ic.restroke(inner, w, int(variant), strokeOf(s))
	var out []float64
	for _, g := range swRE.FindAllStringSubmatch(inner, -1) {
		x, err := strconv.ParseFloat(g[1], 64)
		if err != nil {
			t.Fatalf("stroke-width %q: %v", g[1], err)
		}
		out = append(out, x)
	}
	return out
}

// TestStrokesMatchUpstream checks that the width drawn at any stroke is upstream's, not the
// nearest of the three the geometry snaps to: the slider runs from 1 to 3.
func TestStrokesMatchUpstream(t *testing.T) {
	up := haveNode(t)
	names := []string{"heart", "book", "settings", "scan-qr"}
	strokes := []float64{1, 1.25, 1.5, 1.75, 2, 2.25, 2.5, 2.75, 3}
	variants := []string{"outline", "line-duo", "fill", "solid-tint"}
	script := filepath.Join(t.TempDir(), "sw.mjs")
	const probe = `
import fs from 'node:fs';
const up = process.argv[2];
const { lineMarkup } = await import(up + '/packages/core/src/line.js');
const strokes = JSON.parse(process.argv[3]);
const variants = JSON.parse(process.argv[4]);
const out = {};
for (const n of process.argv.slice(5)) {
  const def = JSON.parse(fs.readFileSync(up + '/icons-line/' + n + '.json', 'utf8'));
  out[n] = {};
  for (const v of variants) {
    out[n][v] = [];
    for (const s of strokes) {
      const m = lineMarkup(def, { s, variant: v });
      out[n][v].push([...m.matchAll(/stroke-width="([^"]*)"/g)].map((x) => +x[1]));
    }
  }
}
process.stdout.write(JSON.stringify(out));
`
	if err := os.WriteFile(script, []byte(probe), 0o644); err != nil {
		t.Fatal(err)
	}
	args := []string{script, up, mustJSON(t, strokes), mustJSON(t, variants)}
	raw, err := exec.Command("node", append(args, names...)...).Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	var want map[string]map[string][][]float64
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		ic := byName(n)
		if ic == nil {
			t.Fatalf("no icon %q", n)
		}
		for vi, vn := range variants {
			for si, s := range strokes {
				got := strokeWidths(t, ic, float32(s), 0, Variant(vi))
				wantW := want[n][vn][si]
				if len(got) != len(wantW) {
					t.Fatalf("%s %s s=%v: %d widths, upstream %d", n, vn, s, len(got), len(wantW))
				}
				for i := range got {
					if d := abs(got[i] - wantW[i]); d > 0.002 {
						t.Errorf("%s %s s=%v: width %d is %.4f, upstream %.4f", n, vn, s, i, got[i], wantW[i])
					}
				}
			}
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
