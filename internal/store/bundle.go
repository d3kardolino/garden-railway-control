package store

import (
	"fmt"
	"time"
)

// BundleVersion is raised whenever the shape of an export changes, so an
// older file can be recognised instead of silently misread.
const BundleVersion = 1

// Bundle is the whole setup in one piece: everything the operator has
// entered, without any of the live state. What a loco is doing right now
// belongs to the layout, not to a backup.
type Bundle struct {
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`

	// Settings holds the connection configuration as it is stored, so a
	// restore brings back the protocol details too.
	Settings map[string]string `json:"settings"`

	Images          []Image          `json:"images"`
	Locos           []Loco           `json:"locos"`
	Consists        []Consist        `json:"consists"`
	Controllers     []Controller     `json:"controllers"`
	TrackPlans      []TrackPlan      `json:"trackPlans"`
	ControllerAreas []ControllerArea `json:"controllerAreas"`
}

// Export reads the whole setup out of the database.
func (s *Store) Export() (Bundle, error) {
	b := Bundle{Version: BundleVersion, CreatedAt: time.Now().UTC(), Settings: map[string]string{}}

	rows, err := s.DB.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return b, err
	}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			rows.Close()
			return b, err
		}
		b.Settings[k] = v
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return b, err
	}

	if b.Images, err = s.Images(); err != nil {
		return b, err
	}
	if b.Locos, err = s.Locos(); err != nil {
		return b, err
	}
	if b.Consists, err = s.Consists(); err != nil {
		return b, err
	}
	if b.Controllers, err = s.Controllers(); err != nil {
		return b, err
	}
	if b.ControllerAreas, err = s.ControllerAreas(); err != nil {
		return b, err
	}

	plans, err := s.TrackPlans()
	if err != nil {
		return b, err
	}
	b.TrackPlans = make([]TrackPlan, 0, len(plans))
	for _, p := range plans {
		full, ok, err := s.TrackPlan(p.ID)
		if err != nil {
			return b, err
		}
		if ok {
			b.TrackPlans = append(b.TrackPlans, full)
		}
	}
	return b, nil
}

// Import replaces the whole setup with the contents of a bundle. All or
// nothing: a file that turns out to be broken halfway through must not
// leave the layout half configured.
//
// withSettings is off by default in the user interface, because the
// connection settings name a serial port that only exists on the machine
// the backup was taken from.
func (s *Store) Import(b Bundle, withSettings bool) error {
	if b.Version != BundleVersion {
		return fmt.Errorf("die Datei ist Fassung %d, erwartet wird %d", b.Version, BundleVersion)
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Reihenfolge wegen der Fremdschlüssel: erst die abhängigen Tabellen.
	for _, t := range []string{
		"controller_areas", "track_areas", "track_tiles", "track_plans",
		"consist_members", "consists", "controllers", "locos", "images",
	} {
		if _, err := tx.Exec(`DELETE FROM ` + t); err != nil {
			return err
		}
	}
	// Everything in settings belongs to the setup and is restored, the app
	// symbol included. Only the connection stays as it is unless asked for,
	// because it names a serial port of the machine the backup came from.
	if withSettings {
		if _, err := tx.Exec(`DELETE FROM settings`); err != nil {
			return err
		}
	} else if _, err := tx.Exec(`DELETE FROM settings WHERE key <> ?`, SettingsKeyConnection); err != nil {
		return err
	}
	for k, v := range b.Settings {
		if k == SettingsKeyConnection && !withSettings {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)`, k, v); err != nil {
			return err
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, img := range b.Images {
		if _, err := tx.Exec(
			`INSERT INTO images (id, filename, content_type, source, label, width, height, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			img.ID, img.Filename, img.ContentType, img.Source, img.Label,
			img.Width, img.Height, img.CreatedAt.UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	for _, l := range b.Locos {
		var imageID any
		if l.ImageID != "" {
			imageID = l.ImageID
		}
		if _, err := tx.Exec(
			`INSERT INTO locos (addr, name, image_id, updated_at) VALUES (?, ?, ?, ?)`,
			l.Addr, l.Name, imageID, now); err != nil {
			return err
		}
	}
	for _, c := range b.Consists {
		res, err := tx.Exec(
			`INSERT INTO consists (name, slot, updated_at) VALUES (?, ?, ?)`,
			c.Name, nullableSlot(c.Slot), now)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for pos, m := range c.Members {
			if _, err := tx.Exec(
				`INSERT INTO consist_members (consist_id, pos, addr, invert) VALUES (?, ?, ?, ?)`,
				id, pos, m.Addr, m.Invert); err != nil {
				return err
			}
		}
	}
	for _, c := range b.Controllers {
		if _, err := tx.Exec(
			`INSERT INTO controllers (id, name, updated_at) VALUES (?, ?, ?)`,
			c.ID, c.Name, now); err != nil {
			return err
		}
	}

	// Die Kennungen der Pläne und Bereiche werden neu vergeben, deshalb
	// muss die Tastenbelegung mit umgeschrieben werden.
	areaIDs := map[int64]int64{}
	for _, p := range b.TrackPlans {
		res, err := tx.Exec(
			`INSERT INTO track_plans (name, cols, rows, updated_at) VALUES (?, ?, ?, ?)`,
			p.Name, p.Cols, p.Rows, now)
		if err != nil {
			return err
		}
		planID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		for _, t := range p.Tiles {
			if _, err := tx.Exec(
				`INSERT INTO track_tiles
				   (plan_id, x, y, kind, rotation, address, invert, address2, invert2, label)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				planID, t.X, t.Y, t.Kind, t.Rotation&7, t.Address, t.Invert,
				t.Address2, t.Invert2, t.Label); err != nil {
				return err
			}
		}
		for _, a := range p.Areas {
			res, err := tx.Exec(
				`INSERT INTO track_areas (plan_id, name, x, y, w, h) VALUES (?, ?, ?, ?, ?, ?)`,
				planID, a.Name, a.X, a.Y, a.W, a.H)
			if err != nil {
				return err
			}
			newID, err := res.LastInsertId()
			if err != nil {
				return err
			}
			areaIDs[a.ID] = newID
		}
	}
	for _, c := range b.ControllerAreas {
		newID, ok := areaIDs[c.AreaID]
		if !ok {
			continue
		}
		if _, err := tx.Exec(
			`INSERT INTO controller_areas (controller, slot, area_id, rotation) VALUES (?, ?, ?, ?)`,
			c.Controller, c.Slot, newID, c.Rotation&3); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func nullableSlot(slot *int) any {
	if slot == nil {
		return nil
	}
	return *slot
}
