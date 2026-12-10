package line

// Bending: the parts whose pose scales them, whose path data has to be rewritten. MyGo draws
// no transform over path data alone, and a part that narrows as a page turns must narrow, not
// move, so the runtime scales the path's numbers about the pose's origin, as upstream's
// scalePath does.

import (
	"math"
	"strconv"
	"strings"

	"github.com/yldm-tech/mygo-kubai-icons/internal/anim"
)

// rewriteBent replaces the paths of every group carrying a bend with their scaled data, and
// drops the data-bend attribute, which MyGo would not take.
func rewriteBent(markup string) string {
	var out strings.Builder
	i := 0
	for {
		k := strings.Index(markup[i:], `data-bend="`)
		if k < 0 {
			out.WriteString(markup[i:])
			return out.String()
		}
		tagStart := strings.LastIndexByte(markup[:i+k], '<')
		if tagStart < 0 {
			return markup
		}
		out.WriteString(markup[i:tagStart])
		// The whole opening tag, and the bend it carries.
		tagEnd := strings.IndexByte(markup[i+k:], '>')
		if tagEnd < 0 {
			return markup
		}
		tagEnd += i + k
		vb := i + k + len(`data-bend="`)
		ve := strings.IndexByte(markup[vb:], '"') + vb
		gx, gy, ox, oy, ok := parseBend(markup[vb:ve])
		if !ok {
			out.WriteString(markup[tagStart : tagEnd+1])
			i = tagEnd + 1
			continue
		}
		head := strings.Replace(markup[tagStart:tagEnd], `data-bend="`+markup[vb:ve]+`"`, "", 1)
		out.WriteString(strings.TrimRight(head, " "))
		out.WriteString(">")
		body, next := groupBody(markup, tagEnd+1)
		out.WriteString(scalePathsIn(body, gx, gy, ox, oy))
		i = next
	}
}

// groupBody returns the markup up to the </g> closing the group opened just before i, and the
// index past it. Groups nest, so it tracks the depth.
func groupBody(s string, i int) (string, int) {
	depth := 1
	j := i
	for j < len(s) {
		open := strings.Index(s[j:], "<g")
		close := strings.Index(s[j:], "</g>")
		if close < 0 {
			return s[i:], len(s)
		}
		if open >= 0 && open < close {
			depth++
			j += open + 2
			continue
		}
		depth--
		j += close
		if depth == 0 {
			return s[i:j], j + len("</g>")
		}
		j += len("</g>")
	}
	return s[i:], len(s)
}

// scalePathsIn scales the d of every path in a group's body.
func scalePathsIn(body string, gx, gy, ox, oy float64) string {
	var out strings.Builder
	i := 0
	for {
		k := strings.Index(body[i:], `d="`)
		if k < 0 {
			out.WriteString(body[i:])
			return out.String()
		}
		out.WriteString(body[i : i+k])
		vb := i + k + len(`d="`)
		ve := strings.IndexByte(body[vb:], '"')
		if ve < 0 {
			out.WriteString(body[i+k:])
			return out.String()
		}
		ve += vb
		out.WriteString(`d="`)
		out.WriteString(ScalePath(body[vb:ve], gx, gy, ox, oy))
		out.WriteString(`"`)
		i = ve + 1
	}
}

func parseBend(s string) (gx, gy, ox, oy float64, ok bool) {
	f := strings.Fields(s)
	if len(f) != 4 {
		return 0, 0, 0, 0, false
	}
	var v [4]float64
	for i := range f {
		n, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return 0, 0, 0, 0, false
		}
		v[i] = n
	}
	return v[0], v[1], v[2], v[3], true
}

var pathArgs = map[byte]int{'m': 2, 'l': 2, 'h': 1, 'v': 1, 'c': 6, 's': 4, 'q': 4, 't': 2, 'a': 7, 'z': 0}

// ScalePath returns path data scaled by kx across and ky down about (ox, oy), as upstream's
// scalePath does: the shape narrows, mirrors when a factor is below 0, and its stroke keeps its
// width because only the coordinates change. Arcs keep their tilt.
func ScalePath(d string, kx, ky, ox, oy float64) string {
	tok := pathTokens(d)
	var out strings.Builder
	var cmd byte
	i := 0
	for i < len(tok) {
		if len(tok[i]) == 1 && isLetter(tok[i][0]) {
			cmd = tok[i][0]
			out.WriteByte(cmd)
			i++
			if pathArgs[lower(cmd)] == 0 {
				continue
			}
		}
		c := lower(cmd)
		n := pathArgs[c]
		if n == 0 || i+n > len(tok) {
			break
		}
		a := make([]float64, n)
		for j := range a {
			a[j], _ = strconv.ParseFloat(tok[i+j], 64)
		}
		i += n
		rel := cmd != upper(cmd)
		X := func(v float64) float64 {
			if rel {
				return v * kx
			}
			return ox + (v-ox)*kx
		}
		Y := func(v float64) float64 {
			if rel {
				return v * ky
			}
			return oy + (v-oy)*ky
		}
		var v []float64
		switch c {
		case 'h':
			v = []float64{X(a[0])}
		case 'v':
			v = []float64{Y(a[0])}
		case 'a':
			flag := a[4]
			if kx*ky < 0 {
				flag = 1 - a[4]
			}
			v = []float64{math.Abs(a[0] * kx), math.Abs(a[1] * ky), a[2], a[3], flag, X(a[5]), Y(a[6])}
		default:
			v = make([]float64, n)
			for j := 0; j < n; j++ {
				if j%2 == 1 {
					v[j] = Y(a[j])
				} else {
					v[j] = X(a[j])
				}
			}
		}
		// A command letter separates itself; numbers need a space between them.
		if out.Len() > 0 && !isLetter(out.String()[out.Len()-1]) {
			out.WriteByte(' ')
		}
		out.WriteString(joinNums(v))
	}
	return out.String()
}

func pathTokens(d string) []string {
	var out []string
	i := 0
	for i < len(d) {
		ch := d[i]
		switch {
		case isLetter(ch):
			out = append(out, string(ch))
			i++
		case ch == '-' || ch == '+' || ch == '.' || (ch >= '0' && ch <= '9'):
			j := i + 1
			for j < len(d) {
				c := d[j]
				if c == 'e' || c == 'E' {
					j++
					if j < len(d) && (d[j] == '-' || d[j] == '+') {
						j++
					}
					continue
				}
				if c == '.' || (c >= '0' && c <= '9') {
					j++
					continue
				}
				break
			}
			out = append(out, d[i:j])
			i = j
		default:
			i++
		}
	}
	return out
}

func joinNums(v []float64) string {
	var b strings.Builder
	var buf [24]byte
	for i, x := range v {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.Write(anim.FormatNum(buf[:0], x))
	}
	return b.String()
}

func isLetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

func lower(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func upper(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 'a' + 'A'
	}
	return c
}
