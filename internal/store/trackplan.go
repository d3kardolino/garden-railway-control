package store

import (
	"database/sql"
	"fmt"
	"time"
)

// Tile kinds of the track diagram. The names travel to the browser as they
// are, so the editor and the renderer agree on one vocabulary.
const (
	TileStraight = "straight"
	TileCurve    = "curve"
	TileTurnLeft = "turnout-left"
	TileTurnRght = "turnout-right"
	TileCrossing = "crossing"
	TileSignal   = "signal"
	TileBuffer   = "buffer"
	TileLabel    = "label"

	// An electric uncoupler: a solenoid like a turnout's, switched with the
	// same telegram, and staying where it was put. "Thrown" means
	// uncoupling; Invert swaps that for a decoder wired the other way.
	TileUncoupler = "uncoupler"

	// Two drives on one tile.
	TileTurnThree  = "turnout-three"
	TileSlipSingle = "slip-single"
	TileSlipDouble = "slip-double"
)

// Tile is one cell of the diagram.
type Tile struct {
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Kind     string `json:"kind"`
	Rotation int    `json:"rotation"`

	// Address of the solenoid decoder; 0 while none is assigned.
	Address int `json:"address"`

	// Invert swaps straight and branch in the display, for a turnout whose
	// decoder is wired the other way round.
	Invert bool `json:"invert"`

	// A three-way turnout and both kinds of slip have two drives, so two
	// addresses sit on one tile.
	Address2 int  `json:"address2"`
	Invert2  bool `json:"invert2"`

	Label string `json:"label,omitempty"`

	// AutoReset puts an uncoupler back to rest ResetSeconds after it was
	// set to uncouple, so a ramp left raised cannot catch a passing train.
	AutoReset    bool `json:"autoReset"`
	ResetSeconds int  `json:"resetSeconds"`
}

// DefaultResetSeconds is how long an uncoupler stays raised unless the tile
// says otherwise.
const DefaultResetSeconds = 30

// ResetAfter is the uncoupler's fall-back delay, with the default filled in.
func (t Tile) ResetAfter() int {
	if t.ResetSeconds <= 0 {
		return DefaultResetSeconds
	}
	return t.ResetSeconds
}

// NeedsAddress reports whether this kind of tile is something to switch.
func (t Tile) NeedsAddress() bool {
	switch t.Kind {
	case TileTurnLeft, TileTurnRght, TileSignal, TileTurnThree, TileSlipSingle, TileSlipDouble,
		TileUncoupler:
		return true
	}
	return false
}

// NeedsSecondAddress reports whether the tile carries a second drive.
func (t Tile) NeedsSecondAddress() bool {
	switch t.Kind {
	case TileTurnThree, TileSlipSingle, TileSlipDouble:
		return true
	}
	return false
}

// Area is a named frame around part of a diagram. Areas may overlap: a
// station throat can belong to two of them.
type Area struct {
	ID     int64  `json:"id"`
	PlanID int64  `json:"planId"`
	Name   string `json:"name"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	W      int    `json:"w"`
	H      int    `json:"h"`
}

// TrackPlan is one diagram with its tiles and areas.
type TrackPlan struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Cols  int    `json:"cols"`
	Rows  int    `json:"rows"`
	Tiles []Tile `json:"tiles"`
	Areas []Area `json:"areas"`
}

// TrackPlans lists the diagrams without their contents, for a picker.
func (s *Store) TrackPlans() ([]TrackPlan, error) {
	rows, err := s.DB.Query(`SELECT id, name, cols, rows FROM track_plans ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TrackPlan{}
	for rows.Next() {
		var p TrackPlan
		if err := rows.Scan(&p.ID, &p.Name, &p.Cols, &p.Rows); err != nil {
			return nil, err
		}
		p.Tiles, p.Areas = []Tile{}, []Area{}
		out = append(out, p)
	}
	return out, rows.Err()
}

// TrackPlan loads one diagram with everything on it.
func (s *Store) TrackPlan(id int64) (TrackPlan, bool, error) {
	var p TrackPlan
	err := s.DB.QueryRow(`SELECT id, name, cols, rows FROM track_plans WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.Cols, &p.Rows)
	if err == sql.ErrNoRows {
		return TrackPlan{}, false, nil
	}
	if err != nil {
		return TrackPlan{}, false, err
	}

	tiles, err := s.DB.Query(
		`SELECT x, y, kind, rotation, address, invert, address2, invert2, label,
		        auto_reset, reset_seconds
		 FROM track_tiles WHERE plan_id = ? ORDER BY y, x`, id)
	if err != nil {
		return TrackPlan{}, false, err
	}
	defer tiles.Close()
	p.Tiles = []Tile{}
	for tiles.Next() {
		var t Tile
		if err := tiles.Scan(&t.X, &t.Y, &t.Kind, &t.Rotation, &t.Address, &t.Invert,
			&t.Address2, &t.Invert2, &t.Label, &t.AutoReset, &t.ResetSeconds); err != nil {
			return TrackPlan{}, false, err
		}
		p.Tiles = append(p.Tiles, t)
	}
	if err := tiles.Err(); err != nil {
		return TrackPlan{}, false, err
	}

	areas, err := s.Areas(id)
	if err != nil {
		return TrackPlan{}, false, err
	}
	p.Areas = areas
	return p, true, nil
}

// Areas lists the frames of one diagram.
func (s *Store) Areas(planID int64) ([]Area, error) {
	rows, err := s.DB.Query(
		`SELECT id, plan_id, name, x, y, w, h FROM track_areas WHERE plan_id = ? ORDER BY id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Area{}
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.ID, &a.PlanID, &a.Name, &a.X, &a.Y, &a.W, &a.H); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AllAreas lists every frame of every diagram, for the cab's key assignment.
func (s *Store) AllAreas() ([]Area, error) {
	rows, err := s.DB.Query(
		`SELECT a.id, a.plan_id, a.name, a.x, a.y, a.w, a.h
		 FROM track_areas a JOIN track_plans p ON p.id = a.plan_id
		 ORDER BY p.name, a.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Area{}
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.ID, &a.PlanID, &a.Name, &a.X, &a.Y, &a.W, &a.H); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CreateTrackPlan starts an empty diagram.
func (s *Store) CreateTrackPlan(name string, cols, rows int) (TrackPlan, error) {
	if name == "" {
		name = "Gleisplan"
	}
	if cols <= 0 {
		cols = 40
	}
	if rows <= 0 {
		rows = 24
	}
	res, err := s.DB.Exec(
		`INSERT INTO track_plans (name, cols, rows, updated_at) VALUES (?, ?, ?, ?)`,
		name, cols, rows, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return TrackPlan{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return TrackPlan{}, err
	}
	return TrackPlan{ID: id, Name: name, Cols: cols, Rows: rows, Tiles: []Tile{}, Areas: []Area{}}, nil
}

// SaveTrackPlan replaces a diagram's name, size and every tile on it. The
// editor sends the whole picture rather than single edits: a diagram is a
// few hundred cells at most, and one round trip is simpler to reason about
// than a stream of deltas.
func (s *Store) SaveTrackPlan(p TrackPlan) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`UPDATE track_plans SET name = ?, cols = ?, rows = ?, updated_at = ? WHERE id = ?`,
		p.Name, p.Cols, p.Rows, time.Now().UTC().Format(time.RFC3339), p.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("Gleisplan %d gibt es nicht", p.ID)
	}
	if _, err := tx.Exec(`DELETE FROM track_tiles WHERE plan_id = ?`, p.ID); err != nil {
		return err
	}
	// Two tiles on one cell would fail on the primary key with an error
	// nobody can act on; say what is actually wrong instead.
	seen := make(map[[2]int]bool, len(p.Tiles))
	for _, t := range p.Tiles {
		if t.X < 0 || t.Y < 0 || t.X >= p.Cols || t.Y >= p.Rows {
			return fmt.Errorf("Kachel %d/%d liegt außerhalb des Plans", t.X, t.Y)
		}
		if seen[[2]int{t.X, t.Y}] {
			return fmt.Errorf("auf Feld %d/%d liegen zwei Kacheln", t.X, t.Y)
		}
		seen[[2]int{t.X, t.Y}] = true
		if _, err := tx.Exec(
			`INSERT INTO track_tiles
			   (plan_id, x, y, kind, rotation, address, invert, address2, invert2, label,
			    auto_reset, reset_seconds)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, t.X, t.Y, t.Kind, t.Rotation&7, t.Address, t.Invert,
			t.Address2, t.Invert2, t.Label, t.AutoReset, t.ResetAfter()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Uncoupler finds the uncoupler on a decoder address, in whichever diagram
// it is drawn. Only one that falls back by itself counts: the rest need no
// help from the server.
func (s *Store) Uncoupler(addr int) (Tile, bool, error) {
	var t Tile
	err := s.DB.QueryRow(
		`SELECT x, y, kind, rotation, address, invert, auto_reset, reset_seconds
		 FROM track_tiles WHERE kind = ? AND address = ? AND auto_reset = 1
		 ORDER BY plan_id LIMIT 1`, TileUncoupler, addr).
		Scan(&t.X, &t.Y, &t.Kind, &t.Rotation, &t.Address, &t.Invert, &t.AutoReset, &t.ResetSeconds)
	if err == sql.ErrNoRows {
		return Tile{}, false, nil
	}
	if err != nil {
		return Tile{}, false, err
	}
	return t, true, nil
}

// DeleteTrackPlan removes a diagram with its tiles and areas.
func (s *Store) DeleteTrackPlan(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM track_plans WHERE id = ?`, id)
	return err
}

// PutArea creates or updates a frame.
func (s *Store) PutArea(a Area) (Area, error) {
	if a.W <= 0 || a.H <= 0 {
		return Area{}, fmt.Errorf("ein Bereich braucht eine Breite und eine Höhe")
	}
	if a.Name == "" {
		a.Name = "Bereich"
	}
	if a.ID == 0 {
		res, err := s.DB.Exec(
			`INSERT INTO track_areas (plan_id, name, x, y, w, h) VALUES (?, ?, ?, ?, ?, ?)`,
			a.PlanID, a.Name, a.X, a.Y, a.W, a.H)
		if err != nil {
			return Area{}, err
		}
		a.ID, err = res.LastInsertId()
		return a, err
	}
	_, err := s.DB.Exec(
		`UPDATE track_areas SET name = ?, x = ?, y = ?, w = ?, h = ? WHERE id = ?`,
		a.Name, a.X, a.Y, a.W, a.H, a.ID)
	return a, err
}

// DeleteArea removes a frame.
func (s *Store) DeleteArea(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM track_areas WHERE id = ?`, id)
	return err
}

// ControllerArea is which area one of a cab's three interlocking keys opens.
type ControllerArea struct {
	Controller int   `json:"controller"`
	Slot       int   `json:"slot"`
	AreaID     int64 `json:"areaId"`

	// Vierteldrehungen im Uhrzeigersinn, mit denen dieses Fahrpult den
	// Ausschnitt anzeigt.
	Rotation int `json:"rotation"`
}

// ControllerAreas lists the key assignments of every cab.
func (s *Store) ControllerAreas() ([]ControllerArea, error) {
	rows, err := s.DB.Query(
		`SELECT controller, slot, COALESCE(area_id, 0), rotation FROM controller_areas
		 WHERE area_id IS NOT NULL ORDER BY controller, slot`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ControllerArea{}
	for rows.Next() {
		var c ControllerArea
		if err := rows.Scan(&c.Controller, &c.Slot, &c.AreaID, &c.Rotation); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// PutControllerArea points one key at an area; area 0 clears it.
func (s *Store) PutControllerArea(c ControllerArea) error {
	if c.AreaID == 0 {
		_, err := s.DB.Exec(
			`DELETE FROM controller_areas WHERE controller = ? AND slot = ?`, c.Controller, c.Slot)
		return err
	}
	_, err := s.DB.Exec(
		`INSERT INTO controller_areas (controller, slot, area_id, rotation) VALUES (?, ?, ?, ?)
		 ON CONFLICT(controller, slot) DO UPDATE SET
		   area_id = excluded.area_id, rotation = excluded.rotation`,
		c.Controller, c.Slot, c.AreaID, c.Rotation&3)
	return err
}
