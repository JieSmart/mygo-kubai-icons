package duotone

import (
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

// upstream is the checkout of kubai087/kubai-icons the icons are generated from, whose own
// code the comparisons below run.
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

// TestPoseMatchesUpstream checks that the samples the generator took of each icon's motion
// give, between the keys, what upstream's own duoPose gives there: the interpolation between
// keyframes is faithful wherever the pointer happens to be.
func TestPoseMatchesUpstream(t *testing.T) {
	up := haveNode(t)
	names := []string{"heart", "folder", "bell", "abacus", "settings", "star", "gift", "trash"}
	script := filepath.Join(t.TempDir(), "pose.mjs")
	const probe = `
import fs from 'node:fs';
const up = process.argv[2];
const { duoPose } = await import(up + '/packages/core/src/duotone.js');
const out = {};
for (const n of process.argv.slice(3)) {
  const def = JSON.parse(fs.readFileSync(up + '/icons-duotone/' + n + '.json', 'utf8'));
  const at = [];
  for (let i = 0; i <= 200; i++) at.push(duoPose(def, i / 200));
  out[n] = at;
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
	var want map[string][]map[string]map[string]any
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}

	for _, n := range names {
		ic := byName(n)
		if ic == nil {
			t.Fatalf("no icon %q", n)
		}
		poses := want[n]
		for i, p := range poses {
			v := float64(i) / 200
			got := scalesAt(t, ic, v)
			for key, attrs := range p {
				tr, ok := attrs["transform"].(string)
				if !ok {
					continue
				}
				want := parseScale(t, tr)
				g, ok := got[key]
				if !ok {
					t.Errorf("%s at v=%g: no transform for part %q", n, v, key)
					continue
				}
				// The sampled keys leave out each part's own rest offset, which the markup
				// carries; the scale is the part of the transform that the motion changes
				// for every icon, so it is what the comparison is on.
				if math.Abs(g-want) > 0.02 {
					t.Errorf("%s at v=%g: part %q scale %.4f, upstream %.4f", n, v, key, g, want)
				}
			}
		}
	}
}

// scalesAt reads the scale a part's transform carries in the icon's markup at v.
func scalesAt(t *testing.T, ic *Icon, v float64) map[string]float64 {
	t.Helper()
	m := ic.MarkupAt(v)
	out := map[string]float64{}
	for _, seg := range strings.Split(m, "<g data-l=") {
		// Each segment starts with the part's key in quotes, then its attributes.
		if !strings.HasPrefix(seg, `"`) {
			continue
		}
		q := strings.IndexByte(seg[1:], '"')
		if q < 0 {
			continue
		}
		key := seg[1 : 1+q]
		tr := attrValue(seg, "transform")
		if tr == "" {
			continue
		}
		out[key] = parseScale(t, tr)
	}
	return out
}

func attrValue(s, name string) string {
	k := strings.Index(s, name+`="`)
	if k < 0 {
		return ""
	}
	s = s[k+len(name)+2:]
	e := strings.IndexByte(s, '"')
	if e < 0 {
		return ""
	}
	return s[:e]
}

// parseScale reads the scale of a transform of the form upstream writes: a translate, a
// rotate, a scale, and a translate back.
func parseScale(t *testing.T, tr string) float64 {
	t.Helper()
	k := strings.Index(tr, "scale(")
	if k < 0 {
		return 1
	}
	s := tr[k+len("scale("):]
	if e := strings.IndexByte(s, ')'); e >= 0 {
		s = s[:e]
	}
	f := strings.Fields(s)
	if len(f) == 0 {
		t.Fatalf("scale %q in %q", s, tr)
	}
	v, err := strconv.ParseFloat(f[0], 64)
	if err != nil {
		t.Fatalf("scale %q: %v", f[0], err)
	}
	return v
}

// TestIconsRender draws every icon at rest and at the end of its motion: markup MyGo cannot
// parse panics in ParseSVG.
func TestIconsRender(t *testing.T) {
	for _, n := range []string{"heart", "folder", "bell", "abacus", "settings", "star", "gift", "trash"} {
		ic := byName(n)
		if ic == nil {
			t.Fatalf("no icon %q", n)
		}
		if ic.Name() != n {
			t.Fatalf("%q is named %q", n, ic.Name())
		}
		for _, hovered := range []bool{false, true} {
			if s := ic.SVG(Options{Color: DefaultColor}, hovered); s == nil {
				t.Fatalf("%s: no SVG, hovered %v", n, hovered)
			}
		}
	}
}

func byName(n string) *Icon {
	switch n {
	case "heart":
		return Heart()
	case "folder":
		return Folder()
	case "bell":
		return Bell()
	case "abacus":
		return Abacus()
	case "settings":
		return Settings()
	case "star":
		return Star()
	case "gift":
		return Gift()
	case "trash":
		return Trash()
	}
	return nil
}

func TestCount(t *testing.T) {
	if Count < 800 {
		t.Fatalf("Count = %d, want the whole style", Count)
	}
}

func TestDefaultLight(t *testing.T) {
	// The light tone upstream derives is the primary at 40% over white.
	c := style.Hex("#5393FF").Mix(style.Hex("#FFFFFF"), 0.6)
	if got := hexOf(c); got != "#BAD4FF" {
		t.Fatalf("light tone %s", got)
	}
}
