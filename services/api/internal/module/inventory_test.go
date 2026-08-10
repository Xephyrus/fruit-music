package module

import "testing"

func TestRouteInventory(t *testing.T) {
	gen := GeneratedDefs()
	manual := ManualDefs()
	all := All()
	t.Logf("gen=%d manual=%d all=%d", len(gen), len(manual), len(all))
	if len(gen) < 400 {
		t.Fatalf("expected ~407 generated routes, got %d", len(gen))
	}
	if len(manual) != 15 {
		t.Fatalf("expected 15 manual routes, got %d", len(manual))
	}
	if len(all) != len(gen)+len(manual) {
		t.Fatalf("All()=%d want gen+manual=%d (no overlap)", len(all), len(gen)+len(manual))
	}
	for _, d := range gen {
		if d.Route == "/api" || d.Route == "" || d.Handle == nil {
			t.Fatalf("bad gen def %#v", d)
		}
	}
	seen := map[string]bool{}
	for _, d := range all {
		if seen[d.Route] {
			t.Fatalf("duplicate route %s", d.Route)
		}
		seen[d.Route] = true
	}
}
