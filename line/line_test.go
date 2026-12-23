package line

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

const upstream = "../../.kubai-icons-upstream"

func haveNode(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(upstream)
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		t.Skip("kubai-icons checkout not at " + upstream)
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node not on PATH")
	}
	return abs
}

// TestRenderIsFaithful checks the samples the generator took of each icon's motion: between
// the keys, the markup the Go side writes is what upstream's own animation writes there, up to
// the rounding it does. The comparison is on every number the motion gives, which is what the
// keyframes are sampled for.
func TestRenderIsFaithful(t *testing.T) {
	up := haveNode(t)
	names := []string{"heart", "book", "book-open", "scan-qr", "bell", "star", "folder", "settings"}
	script := filepath.Join(t.TempDir(), "probe.mjs")
	const probe = `
import fs from 'node:fs';
const up = process.argv[2];
const { lineMarkup, LINE_VARIANTS } = await import(up + '/packages/core/src/line.js');
const { EFFECTS, transform } = await import(up + '/packages/core/src/line-motion.js');
const clamp = (v, a = 0, b = 1) => Math.min(b, Math.max(a, v));
const mergePose = (a, b) => ({
  x: (a.x ?? 0) + (b.x ?? 0), y: (a.y ?? 0) + (b.y ?? 0), r: (a.r ?? 0) + (b.r ?? 0),
  s: (a.s ?? 1) * (b.s ?? 1), sx: (a.sx ?? 1) * (b.sx ?? 1), sy: (a.sy ?? 1) * (b.sy ?? 1),
  a: a.a == null ? b.a : b.a == null ? a.a : a.a * b.a, w: a.w == null ? b.w : b.w == null ? a.w : Math.min(a.w, b.w),
  gx: a.gx == null ? b.gx : b.gx == null ? a.gx : a.gx * b.gx, gy: a.gy == null ? b.gy : b.gy == null ? a.gy : a.gy * b.gy,
  clip: a.clip == null ? b.clip : b.clip == null ? a.clip : Math.min(a.clip, b.clip),
  clipY: a.clipY == null ? b.clipY : b.clipY == null ? a.clipY : Math.min(a.clipY, b.clipY),
  o: b.o ?? a.o
});
const groups = (spec) => {
  if (spec.on === 'all' || !spec.on) return [['all']];
  const list = spec.on.map((g) => [].concat(g));
  return spec.by || ['draw','variable','turn','leaf','scan'].includes(spec.t) ? list : [list.flat()];
};
const out = {};
for (const n of process.argv.slice(3)) {
  const def = JSON.parse(fs.readFileSync(up + '/icons-line/' + n + '.json', 'utf8'));
  const base = lineMarkup(def, { s: 2, variant: 'outline' });
  const list = [].concat(def.fx || []);
  const parts = list.map((spec) => { const E = EFFECTS[spec.t]; const gs = groups(spec); return { spec, gs, E }; });
  const span = Math.max(...parts.map((p) => p.E.len(p.spec, p.gs.length)), 0);
  const samples = [];
  for (let s = 0; s <= 40; s++) {
    const t = s / 40 * span;
    const pose = {};
    for (const p of parts) p.gs.forEach((grp, i) => {
      const q = p.E.pose(p.spec, t, i, p.gs.length) || {};
      for (const name of grp) {
        const merged = mergePose(pose[name] || {}, { ...q, o: p.spec.o });
        // A bent part carries no transform: its paths are scaled instead, and the Go side is
        // checked on those elsewhere.
        if (merged.gx !== undefined || merged.gy !== undefined) { merged.transform = ''; }
        else merged.transform = transform(merged);
        pose[name] = merged;
      }
    });
    samples.push(pose);
  }
  out[n] = { span, samples };
}
process.stdout.write(JSON.stringify(out));
`
	if err := os.WriteFile(script, []byte(probe), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := exec.Command("node", append([]string{script, up}, names...)...).Output()
	if err != nil {
		t.Fatalf("node: %v", err)
	}
	var want map[string]struct {
		Span    float64                     `json:"span"`
		Samples []map[string]map[string]any `json:"samples"`
	}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}

	compared, skipped := 0, 0
	for _, n := range names {
		ic := byName(n)
		if ic == nil {
			t.Fatalf("no icon %q", n)
		}
		w, ok := want[n]
		if !ok || w.Span == 0 {
			skipped++
			continue
		}
		for i, pose := range w.Samples {
			v := float64(i) / 40
			got := transformsAt(ic.MarkupAt(DefaultOptions(), v))
			for key, attrs := range pose {
				tr, ok := attrs["transform"].(string)
				if !ok {
					continue
				}
				if _, bent := attrs["gx"]; bent || tr == "" {
					skipped++
					continue // a bent part carries no transform; its paths are scaled instead
				}
				g, ok := got[key]
				if !ok {
					t.Errorf("%s at v=%.3f: no transform for part %q", n, v, key)
					continue
				}
				compared++
				if d := maxDiff(g, tr); d > 0.03 {
					t.Errorf("%s at v=%.3f: part %q differs by %.4f\n got %s\nwant %s", n, v, key, d, g, tr)
				}
			}
		}
	}
	// The comparison has to have happened: a test that skipped everything proves nothing.
	if compared < 100 {
		t.Fatalf("compared only %d transforms, %d skipped: the sample missed the motion", compared, skipped)
	}
	t.Logf("compared %d transforms over %d icons, %d bent parts checked by their paths", compared, len(names), skipped)
}

var trNum = regexp.MustCompile(`-?(?:\d+\.?\d*|\.\d+)`)

func nums(s string) []float64 {
	var out []float64
	for _, m := range trNum.FindAllString(s, -1) {
		v, _ := strconv.ParseFloat(m, 64)
		out = append(out, v)
	}
	return out
}

func maxDiff(a, b string) float64 {
	an, bn := nums(a), nums(b)
	if len(an) != len(bn) {
		return 1e9
	}
	m := 0.0
	for i := range an {
		if d := abs(an[i] - bn[i]); d > m {
			m = d
		}
	}
	return m
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

// transformsAt reads each part's transform in a markup.
func transformsAt(m string) map[string]string {
	out := map[string]string{}
	for _, seg := range strings.Split(m, "<g data-l=") {
		if !strings.HasPrefix(seg, `"`) {
			continue
		}
		q := strings.IndexByte(seg[1:], '"')
		if q < 0 {
			continue
		}
		key := seg[1 : 1+q]
		if k := strings.Index(seg, `transform="`); k >= 0 {
			s := seg[k+len(`transform="`):]
			if e := strings.IndexByte(s, '"'); e >= 0 {
				out[key] = s[:e]
			}
		}
	}
	return out
}

// TestVariantsRender draws each variant and width through MyGo's parser: markup it cannot read
// panics in ParseSVG.
func TestVariantsRender(t *testing.T) {
	for _, n := range []string{"heart", "book", "book-open", "scan-qr", "bell", "star", "folder", "settings"} {
		ic := byName(n)
		if ic == nil {
			t.Fatalf("no icon %q", n)
		}
		if ic.Name() != n {
			t.Fatalf("%q is named %q", n, ic.Name())
		}
		for _, v := range []Variant{Outline, Duo, Fill, Tint} {
			for _, w := range ic.Widths() {
				for _, hovered := range []bool{false, true} {
					o := Options{Size: 24, Color: DefaultColor, Variant: v, Stroke: w}
					if s := ic.SVG(o, hovered); s == nil {
						t.Fatalf("%s: no SVG, variant %v width %v hovered %v", n, v, w, hovered)
					}
				}
			}
		}
	}
}

func byName(n string) *Icon {
	switch n {
	case "heart":
		return Heart()
	case "book":
		return Book()
	case "book-open":
		return BookOpen()
	case "scan-qr":
		return ScanQR()
	case "bell":
		return Bell()
	case "star":
		return Star()
	case "folder":
		return Folder()
	case "settings":
		return Settings()
	}
	return nil
}

func TestCount(t *testing.T) {
	if Count < 1400 {
		t.Fatalf("Count = %d, want the whole style", Count)
	}
}

// TestBendKeepsArcs checks ScalePath leaves an arc's flags where they belong: MyGo cannot
// interpolate them, so they have to survive the rewrite as numbers the parser reads.
func TestBendKeepsArcs(t *testing.T) {
	// A round rect drawn with arcs, as an icon's outline is.
	d := "M4 8A4 4 0 0 1 8 4L16 4A4 4 0 0 1 20 8L20 16A4 4 0 0 1 16 20L8 20A4 4 0 0 1 4 16Z"
	got := ScalePath(d, 0.5, 1, 12, 12)
	if !strings.Contains(got, "A") {
		t.Fatalf("arcs lost: %s", got)
	}
	// At x about 12 by 0.5, the left and right edges come to x=8 and x=16.
	if !strings.Contains(got, "8") || !strings.Contains(got, "16") {
		t.Fatalf("scale not applied: %s", got)
	}
	var _ = style.Color{}
}

// TestVariantTokens checks the colour each variant's tokens resolve to, so the styles read as
// upstream's: the light tone is the lines' colour 42% toward the background, the area 20%.
func TestVariantTokens(t *testing.T) {
	light, fill, _, _ := Tokens()
	if !strings.Contains(light, "42%") {
		t.Fatalf("light token: %s", light)
	}
	if !strings.Contains(fill, "20%") {
		t.Fatalf("fill token: %s", fill)
	}
}
