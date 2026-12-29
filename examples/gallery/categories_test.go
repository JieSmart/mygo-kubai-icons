package main

import (
	"testing"

	"github.com/JieSmart/mygo-kubai-icons/all"
)

// TestEveryCategoryHasAnIcon checks that the sidebar holds an icon for each category upstream
// names: the categories come from the generated data, the icons from a hand-kept map, and a
// category the map misses draws a nil icon, which crashes the gallery as it mounts.
func TestEveryCategoryHasAnIcon(t *testing.T) {
	for _, cat := range all.Categories {
		icon, ok := categoryIcons[cat.ID]
		if !ok {
			t.Fatalf("category %s has no icon in categoryIcons", cat.ID)
		}
		if icon() == nil {
			t.Fatalf("category %s: its icon function returns nil", cat.ID)
		}
	}
}

// TestCategoryIconsSitInTheirCategory checks that each category shows an icon upstream files
// under it, so the sidebar says what the category holds.
func TestCategoryIconsSitInTheirCategory(t *testing.T) {
	in := map[string]string{}
	for _, e := range all.Browse(all.Layered) {
		if e.Name == e.Base {
			in[e.Name] = e.Category
		}
	}
	for id, fn := range categoryIcons {
		name := fn().Name()
		if got := in[name]; got != id {
			t.Fatalf("category %s shows %s, which upstream files under %q", id, name, got)
		}
	}
}
