// Package anim holds the motion data every icon style of this module is made of: markup
// templates with numeric holes, and tracks of keyframes that give those numbers along a
// motion. Each style's generated data is these two things, packed; the runtime here
// interpolates between keyframes and writes the markup a painter can draw.
//
// A track's keys are [progress, template, slot values...], progress from 0 at rest to 1 at the
// end of the motion. Neighbouring keys that name the same template interpolate slot by slot;
// where the template changes, the nearer key is taken whole, as a pose that swaps parts has no
// in-between.
package anim

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"encoding/json"
	"io"
	"strconv"
	"strings"
)

// A Template is markup with holes: Text[0], then for each i the number in slot Refs[i]
// followed by Text[i+1].
type Template struct {
	Text []string `json:"text"`
	Refs []int    `json:"refs"`
}

// A Track is one run of keyframes over a motion: keys of [progress, template, slot values...].
type Track struct {
	Keys [][]float64 `json:"keys"`
}

// A Pose is one moment of a motion: a template and its slot values.
type Pose struct {
	T     int
	Slots []float64
}

// At returns the pose of the track at progress v, interpolating between the keyframes around
// it when they share a template, and taking the nearer one when they do not.
func (tr *Track) At(v float64) Pose {
	keys := tr.Keys
	v = min(max(v, 0), 1)
	i := 1
	for i < len(keys)-1 && keys[i][0] < v {
		i++
	}
	a, b := keys[i-1], keys[i]
	span := b[0] - a[0]
	k := 0.0
	if span > 0 {
		k = (v - a[0]) / span
	}
	if a[1] != b[1] {
		if k < 0.5 {
			return Pose{T: int(a[1]), Slots: a[2:]}
		}
		return Pose{T: int(b[1]), Slots: b[2:]}
	}
	return Pose{T: int(a[1]), Slots: Lerp(a[2:], b[2:], k)}
}

// Lerp interpolates two slot lists.
func Lerp(a, b []float64, k float64) []float64 {
	out := make([]float64, len(a))
	for i := range a {
		out[i] = a[i] + (b[i]-a[i])*k
	}
	return out
}

// Render writes the markup of a pose.
func (t *Template) Render(slots []float64) string {
	var sb strings.Builder
	sb.WriteString(t.Text[0])
	var buf [24]byte
	for i, r := range t.Refs {
		sb.Write(FormatNum(buf[:0], slots[r]))
		sb.WriteString(t.Text[i+1])
	}
	return sb.String()
}

// FormatNum writes n with at most three decimals, as upstream rounds its geometry.
func FormatNum(b []byte, n float64) []byte {
	b = strconv.AppendFloat(b, float64(int64(n*1000+copysignHalf(n)))/1000, 'f', -1, 64)
	return b
}

func copysignHalf(n float64) float64 {
	if n < 0 {
		return -0.5
	}
	return 0.5
}

// Decode unpacks a deflated, base64-encoded JSON blob into v. It panics on data in error: the
// data is generated and tested, so an error is a bug in this module, not in the program
// using it.
func Decode(blob string, v any) {
	raw, err := io.ReadAll(flate.NewReader(base64.NewDecoder(base64.StdEncoding, strings.NewReader(strings.ReplaceAll(blob, "\n", "")))))
	if err != nil {
		panic("kubai: corrupt icon data: " + err.Error())
	}
	if err := json.NewDecoder(bytes.NewReader(raw)).Decode(v); err != nil {
		panic("kubai: corrupt icon data: " + err.Error())
	}
}
