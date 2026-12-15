package store

import (
	"path/filepath"
	"testing"
)

func TestUncouplerSettingsAreKept(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p, err := st.CreateTrackPlan("Test", 5, 5)
	if err != nil {
		t.Fatal(err)
	}
	p.Tiles = []Tile{
		{X: 0, Y: 0, Kind: TileUncoupler, Address: 9, Invert: true, AutoReset: true, ResetSeconds: 12},
		// Ohne Angabe gilt die Vorgabe.
		{X: 1, Y: 0, Kind: TileUncoupler, Address: 10},
	}
	if err := st.SaveTrackPlan(p); err != nil {
		t.Fatal(err)
	}
	got, _, err := st.TrackPlan(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	a, b := got.Tiles[0], got.Tiles[1]
	if !a.AutoReset || a.ResetSeconds != 12 || !a.Invert {
		t.Fatalf("Entkuppler 9 verlor seine Einstellungen: %+v", a)
	}
	if b.AutoReset || b.ResetSeconds != DefaultResetSeconds {
		t.Fatalf("Entkuppler 10: %+v, erwartet aus und %d s", b, DefaultResetSeconds)
	}

	if _, ok, _ := st.Uncoupler(10); ok {
		t.Fatal("Entkuppler ohne Rückfall als selbstrückstellend gefunden")
	}
	u, ok, err := st.Uncoupler(9)
	if err != nil || !ok || u.ResetAfter() != 12 {
		t.Fatalf("Entkuppler 9 nicht gefunden: %+v %v %v", u, ok, err)
	}
}
