package store

import (
	"path/filepath"
	"testing"
)

func TestMigrationsRunOnAFreshDatabase(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	want := []string{
		"settings", "images", "locos", "consists", "consist_members",
		"controllers", "track_plans", "track_tiles", "track_areas", "controller_areas",
	}
	for _, table := range want {
		var n int
		if err := st.DB.QueryRow(
			`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`,
			table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("Tabelle %q fehlt", table)
		}
	}
}

func TestOpeningTwiceIsHarmless(t *testing.T) {
	// Migrations must be able to run against a database that is already up
	// to date — every restart does exactly that.
	path := filepath.Join(t.TempDir(), "test.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	first.Close()

	second, err := Open(path)
	if err != nil {
		t.Fatalf("zweites Öffnen schlug fehl: %v", err)
	}
	second.Close()
}

func TestAFailingMigrationLeavesNothingBehind(t *testing.T) {
	// The guard that cost us a broken database once: a migration with a
	// mistake in its second statement must not leave the first one applied.
	saved := migrations
	defer func() { migrations = saved }()
	migrations = append(append([]string{}, saved...),
		`CREATE TABLE probe_ok (id INTEGER); CREATE TABLE probe_broken (`)

	path := filepath.Join(t.TempDir(), "test.db")
	if _, err := Open(path); err == nil {
		t.Fatal("die kaputte Migration wurde angenommen")
	}

	migrations = saved
	st, err := Open(path)
	if err != nil {
		t.Fatalf("nach dem Fehlschlag ließ sich die Datenbank nicht öffnen: %v", err)
	}
	defer st.Close()
	var n int
	if err := st.DB.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE name = 'probe_ok'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("die halb angewandte Migration hat eine Tabelle hinterlassen")
	}
}

func TestTrackPlanRoundTrip(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	plan, err := st.CreateTrackPlan("Garten", 20, 10)
	if err != nil {
		t.Fatal(err)
	}
	plan.Tiles = []Tile{
		{X: 1, Y: 2, Kind: TileStraight},
		{X: 2, Y: 2, Kind: TileTurnLeft, Rotation: 1, Address: 7, Invert: true},
		{X: 3, Y: 2, Kind: TileLabel, Label: "Gleis 1"},
	}
	if err := st.SaveTrackPlan(plan); err != nil {
		t.Fatal(err)
	}

	got, ok, err := st.TrackPlan(plan.ID)
	if err != nil || !ok {
		t.Fatalf("Plan nicht gefunden: %v", err)
	}
	if len(got.Tiles) != 3 {
		t.Fatalf("%d Kacheln geladen, erwartet 3", len(got.Tiles))
	}
	turnout := got.Tiles[1]
	if turnout.Kind != TileTurnLeft || turnout.Address != 7 || !turnout.Invert || turnout.Rotation != 1 {
		t.Fatalf("Weiche kam anders zurück: %+v", turnout)
	}
	if got.Tiles[2].Label != "Gleis 1" {
		t.Fatalf("Beschriftung verloren: %+v", got.Tiles[2])
	}

	// Saving again replaces the whole picture rather than adding to it.
	plan.Tiles = []Tile{{X: 0, Y: 0, Kind: TileBuffer}}
	if err := st.SaveTrackPlan(plan); err != nil {
		t.Fatal(err)
	}
	got, _, _ = st.TrackPlan(plan.ID)
	if len(got.Tiles) != 1 {
		t.Fatalf("nach dem zweiten Speichern %d Kacheln, erwartet 1", len(got.Tiles))
	}
}

func TestTilesOutsideThePlanAreRefused(t *testing.T) {
	st, _ := Open(filepath.Join(t.TempDir(), "test.db"))
	defer st.Close()
	plan, _ := st.CreateTrackPlan("klein", 4, 4)
	plan.Tiles = []Tile{{X: 1, Y: 1, Kind: TileStraight}, {X: 9, Y: 1, Kind: TileStraight}}
	if err := st.SaveTrackPlan(plan); err == nil {
		t.Fatal("eine Kachel außerhalb des Plans wurde angenommen")
	}
	// Nothing of the botched save may remain.
	got, _, _ := st.TrackPlan(plan.ID)
	if len(got.Tiles) != 0 {
		t.Fatalf("%d Kacheln überlebten den Fehlschlag", len(got.Tiles))
	}
}

func TestAreasAndControllerKeys(t *testing.T) {
	st, _ := Open(filepath.Join(t.TempDir(), "test.db"))
	defer st.Close()
	plan, _ := st.CreateTrackPlan("Garten", 20, 10)

	area, err := st.PutArea(Area{PlanID: plan.ID, Name: "Bahnhof", X: 1, Y: 1, W: 6, H: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.PutArea(Area{PlanID: plan.ID, Name: "leer", W: 0, H: 3}); err == nil {
		t.Fatal("ein Bereich ohne Breite wurde angenommen")
	}

	if err := st.PutControllerArea(ControllerArea{Controller: 1, Slot: 2, AreaID: area.ID}); err != nil {
		t.Fatal(err)
	}
	keys, err := st.ControllerAreas()
	if err != nil || len(keys) != 1 || keys[0].AreaID != area.ID {
		t.Fatalf("Tastenbelegung: %+v (%v)", keys, err)
	}

	// Deleting the plan takes its areas, and the key assignment with them.
	if err := st.DeleteTrackPlan(plan.ID); err != nil {
		t.Fatal(err)
	}
	if areas, _ := st.AllAreas(); len(areas) != 0 {
		t.Fatalf("Bereiche überlebten das Löschen des Plans: %+v", areas)
	}
	if keys, _ := st.ControllerAreas(); len(keys) != 0 {
		t.Fatalf("Tastenbelegung zeigt auf einen gelöschten Bereich: %+v", keys)
	}
}

func TestTwoTilesOnOneCellAreRefusedClearly(t *testing.T) {
	st, _ := Open(filepath.Join(t.TempDir(), "test.db"))
	defer st.Close()
	plan, _ := st.CreateTrackPlan("Bahnhof", 10, 10)
	plan.Tiles = []Tile{{X: 3, Y: 3, Kind: TileStraight}, {X: 3, Y: 3, Kind: TileSignal}}
	err := st.SaveTrackPlan(plan)
	if err == nil {
		t.Fatal("zwei Kacheln auf einem Feld wurden angenommen")
	}
	if want := "auf Feld 3/3 liegen zwei Kacheln"; err.Error() != want {
		t.Fatalf("Meldung %q, erwartet %q", err.Error(), want)
	}
}

func TestExportAndImportRoundTrip(t *testing.T) {
	// Eine Sicherung muss die ganze Einrichtung zurückbringen — auch die
	// Verweise zwischen Lok und Bild und zwischen Taste und Bereich, deren
	// Kennungen beim Einlesen neu vergeben werden.
	src, _ := Open(filepath.Join(t.TempDir(), "quelle.db"))
	defer src.Close()

	if err := src.PutImage(Image{ID: "bild1", Filename: "lok.png", ContentType: "image/png",
		Source: "library", Label: "Harzkamel", Width: 200, Height: 80}); err != nil {
		t.Fatal(err)
	}
	if err := src.PutLoco(Loco{Addr: 5, Name: "Harzkamel", ImageID: "bild1"}); err != nil {
		t.Fatal(err)
	}
	if err := src.PutController(Controller{ID: 1, Name: "Garten"}); err != nil {
		t.Fatal(err)
	}
	plan, _ := src.CreateTrackPlan("Bahnhof", 20, 10)
	plan.Tiles = []Tile{
		{X: 2, Y: 3, Kind: TileStraight},
		{X: 3, Y: 3, Kind: TileTurnLeft, Rotation: 5, Address: 7, Invert: true, Address2: 9},
	}
	if err := src.SaveTrackPlan(plan); err != nil {
		t.Fatal(err)
	}
	area, _ := src.PutArea(Area{PlanID: plan.ID, Name: "Westkopf", X: 1, Y: 2, W: 6, H: 4})
	if err := src.PutControllerArea(ControllerArea{
		Controller: 1, Slot: 2, AreaID: area.ID, Rotation: 1}); err != nil {
		t.Fatal(err)
	}

	bundle, err := src.Export()
	if err != nil {
		t.Fatal(err)
	}

	// In eine frische Datenbank einlesen, so wie beim Umzug auf einen
	// anderen Rechner.
	dst, _ := Open(filepath.Join(t.TempDir(), "ziel.db"))
	defer dst.Close()
	if err := dst.Import(bundle, false); err != nil {
		t.Fatal(err)
	}

	locos, _ := dst.Locos()
	if len(locos) != 1 || locos[0].Name != "Harzkamel" || locos[0].ImageID != "bild1" {
		t.Fatalf("Lok kam anders zurück: %+v", locos)
	}
	if cs, _ := dst.Controllers(); len(cs) != 1 || cs[0].Name != "Garten" {
		t.Fatalf("Steuerung kam anders zurück: %+v", cs)
	}

	plans, _ := dst.TrackPlans()
	if len(plans) != 1 {
		t.Fatalf("%d Gleispläne, erwartet 1", len(plans))
	}
	full, _, _ := dst.TrackPlan(plans[0].ID)
	if len(full.Tiles) != 2 {
		t.Fatalf("%d Kacheln, erwartet 2", len(full.Tiles))
	}
	w := full.Tiles[1]
	if w.Kind != TileTurnLeft || w.Address != 7 || !w.Invert || w.Address2 != 9 || w.Rotation != 5 {
		t.Fatalf("Weiche kam anders zurück: %+v", w)
	}
	if len(full.Areas) != 1 || full.Areas[0].Name != "Westkopf" {
		t.Fatalf("Bereich kam anders zurück: %+v", full.Areas)
	}

	// Der Verweis der Taste muss auf die neue Kennung des Bereichs zeigen.
	keys, _ := dst.ControllerAreas()
	if len(keys) != 1 {
		t.Fatalf("%d Tastenbelegungen, erwartet 1", len(keys))
	}
	if keys[0].AreaID != full.Areas[0].ID {
		t.Fatalf("Taste zeigt auf Bereich %d, der Bereich hat aber %d",
			keys[0].AreaID, full.Areas[0].ID)
	}
	if keys[0].Rotation != 1 {
		t.Fatalf("Drehung ging verloren: %+v", keys[0])
	}
}

func TestImportRefusesAnotherVersion(t *testing.T) {
	st, _ := Open(filepath.Join(t.TempDir(), "test.db"))
	defer st.Close()
	if err := st.Import(Bundle{Version: 99}, false); err == nil {
		t.Fatal("eine Sicherung fremder Fassung wurde angenommen")
	}
}

func TestAFailedImportChangesNothing(t *testing.T) {
	// Alles oder nichts: Eine Sicherung, die mittendrin nicht passt, darf
	// die bestehende Einrichtung nicht halb überschreiben.
	st, _ := Open(filepath.Join(t.TempDir(), "test.db"))
	defer st.Close()
	if err := st.PutLoco(Loco{Addr: 3, Name: "Stainz"}); err != nil {
		t.Fatal(err)
	}

	bad := Bundle{Version: BundleVersion}
	bad.Locos = []Loco{{Addr: 4, Name: "Neu"}, {Addr: 4, Name: "Nochmal"}}
	if err := st.Import(bad, false); err == nil {
		t.Fatal("die widersprüchliche Sicherung wurde angenommen")
	}
	locos, _ := st.Locos()
	if len(locos) != 1 || locos[0].Name != "Stainz" {
		t.Fatalf("die alte Einrichtung wurde angetastet: %+v", locos)
	}
}

// Das App-Logo gehört zur Einrichtung und kommt mit jeder Sicherung zurück,
// auch wenn die Verbindungseinstellungen außen vor bleiben.
func TestLogoTravelsWithABackup(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.DB.Close()

	logo := []byte{0x89, 'P', 'N', 'G', 1, 2, 3}
	if err := st.SetLogo(logo); err != nil {
		t.Fatal(err)
	}
	if err := st.SetJSON(SettingsKeyConnection, map[string]string{"port": "/dev/cu.alt"}); err != nil {
		t.Fatal(err)
	}
	b, err := st.Export()
	if err != nil {
		t.Fatal(err)
	}

	if err := st.DeleteLogo(); err != nil {
		t.Fatal(err)
	}
	if err := st.SetJSON(SettingsKeyConnection, map[string]string{"port": "/dev/ttyUSB0"}); err != nil {
		t.Fatal(err)
	}
	if err := st.Import(b, false); err != nil {
		t.Fatal(err)
	}

	got, ok, err := st.Logo()
	if err != nil || !ok || string(got) != string(logo) {
		t.Fatalf("Logo nach dem Einlesen: %v %v %v", got, ok, err)
	}
	var conn map[string]string
	if _, err := st.GetJSON(SettingsKeyConnection, &conn); err != nil || conn["port"] != "/dev/ttyUSB0" {
		t.Fatalf("Verbindung wurde überschrieben: %v %v", conn, err)
	}
}
