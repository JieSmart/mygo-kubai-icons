package all

import "testing"

// TestLookupAcrossStyles checks that a name the three styles share is found in each, and that
// the counts add up to what was generated.
func TestLookupAcrossStyles(t *testing.T) {
	c := Counts()
	if c[Layered] < 3000 || c[TwoTone] < 800 || c[LineStyle] < 1400 {
		t.Fatalf("counts %v: a style lost icons", c)
	}
	got := Lookup("heart")
	if len(got) != 3 {
		t.Fatalf("Lookup(heart) found %d styles, want 3", len(got))
	}
	for _, f := range got {
		switch f.Style {
		case Layered:
			if f.Layered == nil || f.Layered.Name() != "heart" {
				t.Fatalf("layered heart: %+v", f)
			}
		case TwoTone:
			if f.TwoToneIcon == nil || f.TwoToneIcon.Name() != "heart" {
				t.Fatalf("two-tone heart: %+v", f)
			}
		case LineStyle:
			if f.LineIcon == nil || f.LineIcon.Name() != "heart" {
				t.Fatalf("line heart: %+v", f)
			}
		}
	}
	if f := Lookup("no-such-icon"); len(f) != 0 {
		t.Fatalf("Lookup(no-such-icon) = %v", f)
	}
}

// TestNamesAreIndexed checks that Names lists what Lookup finds, so a picker built on one sees
// the same set as a lookup on the other.
func TestNamesAreIndexed(t *testing.T) {
	for _, s := range Styles {
		names := Names(s)
		if len(names) == 0 {
			t.Fatalf("%v has no names", s)
		}
		if got := Counts()[s]; len(names) != got {
			t.Fatalf("%v: %d names, %d icons", s, len(names), got)
		}
		name := names[len(names)/2]
		found := false
		for _, f := range Lookup(name) {
			if f.Style == s && f.Name == name {
				found = true
			}
		}
		if !found {
			t.Fatalf("%v: Lookup(%q) missed an icon Names has", s, name)
		}
	}
}

func TestStyleString(t *testing.T) {
	for _, s := range Styles {
		if s.String() == "" {
			t.Fatalf("style %d has no name", s)
		}
	}
}
