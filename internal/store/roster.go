package store

import (
	"database/sql"
	"fmt"
	"time"
)

// Image is a picture that can be assigned to a loco: either one of the LGB
// catalogue silhouettes shipped as a library, or a photograph the operator
// uploaded.
type Image struct {
	ID          string    `json:"id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"contentType"`
	Source      string    `json:"source"`
	Label       string    `json:"label"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	CreatedAt   time.Time `json:"createdAt"`
}

// Image sources.
const (
	SourceLibrary = "library"
	SourceUpload  = "upload"
)

// Loco is one entry of the roster.
type Loco struct {
	Addr    int    `json:"addr"`
	Name    string `json:"name"`
	ImageID string `json:"imageId,omitempty"`
}

// ConsistMember is one loco inside a double header. Invert reverses that
// loco's direction, for an engine coupled the other way round.
type ConsistMember struct {
	Addr   int  `json:"addr"`
	Invert bool `json:"invert"`
}

// Consist is a double header. Slot records which of the central's stored
// combinations this is, where that is known.
type Consist struct {
	ID      int64           `json:"id"`
	Name    string          `json:"name"`
	Slot    *int            `json:"slot,omitempty"`
	Members []ConsistMember `json:"members"`
}

// --- images -----------------------------------------------------------------

// PutImage stores image metadata. The bytes live on disk next to the database.
func (s *Store) PutImage(img Image) error {
	_, err := s.DB.Exec(
		`INSERT INTO images (id, filename, content_type, source, label, width, height, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET label = excluded.label`,
		img.ID, img.Filename, img.ContentType, img.Source, img.Label,
		img.Width, img.Height, time.Now().UTC().Format(time.RFC3339))
	return err
}

// Images lists the picture library, newest uploads first and the catalogue
// silhouettes after them.
func (s *Store) Images() ([]Image, error) {
	rows, err := s.DB.Query(
		`SELECT id, filename, content_type, source, label, width, height, created_at
		 FROM images ORDER BY source = 'library', label`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Image{}
	for rows.Next() {
		var img Image
		var created string
		if err := rows.Scan(&img.ID, &img.Filename, &img.ContentType, &img.Source,
			&img.Label, &img.Width, &img.Height, &created); err != nil {
			return nil, err
		}
		img.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, img)
	}
	return out, rows.Err()
}

// Image looks one picture up.
func (s *Store) Image(id string) (Image, bool, error) {
	var img Image
	var created string
	err := s.DB.QueryRow(
		`SELECT id, filename, content_type, source, label, width, height, created_at
		 FROM images WHERE id = ?`, id).
		Scan(&img.ID, &img.Filename, &img.ContentType, &img.Source, &img.Label,
			&img.Width, &img.Height, &created)
	if err == sql.ErrNoRows {
		return Image{}, false, nil
	}
	if err != nil {
		return Image{}, false, err
	}
	img.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return img, true, nil
}

// DeleteImage removes the metadata; locos using it fall back to no picture.
func (s *Store) DeleteImage(id string) error {
	_, err := s.DB.Exec(`DELETE FROM images WHERE id = ?`, id)
	return err
}

// HasLibrary reports whether the catalogue silhouettes were imported already.
func (s *Store) HasLibrary() (bool, error) {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM images WHERE source = ?`, SourceLibrary).Scan(&n)
	return n > 0, err
}

// --- locos ------------------------------------------------------------------

// Locos returns the roster.
func (s *Store) Locos() ([]Loco, error) {
	rows, err := s.DB.Query(
		`SELECT addr, name, COALESCE(image_id, '') FROM locos ORDER BY addr`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Loco{}
	for rows.Next() {
		var l Loco
		if err := rows.Scan(&l.Addr, &l.Name, &l.ImageID); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// PutLoco creates or updates a roster entry. An empty name deletes it, so
// that clearing the field in the UI does the obvious thing.
func (s *Store) PutLoco(l Loco) error {
	if l.Name == "" {
		_, err := s.DB.Exec(`DELETE FROM locos WHERE addr = ?`, l.Addr)
		return err
	}
	var image any
	if l.ImageID != "" {
		image = l.ImageID
	}
	_, err := s.DB.Exec(
		`INSERT INTO locos (addr, name, image_id, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(addr) DO UPDATE SET
		   name = excluded.name, image_id = excluded.image_id, updated_at = excluded.updated_at`,
		l.Addr, l.Name, image, time.Now().UTC().Format(time.RFC3339))
	return err
}

// --- consists ----------------------------------------------------------------

// Consists returns every stored double header with its members in order.
func (s *Store) Consists() ([]Consist, error) {
	rows, err := s.DB.Query(`SELECT id, name, slot FROM consists ORDER BY slot, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Consist{}
	for rows.Next() {
		var c Consist
		var slot sql.NullInt64
		if err := rows.Scan(&c.ID, &c.Name, &slot); err != nil {
			return nil, err
		}
		if slot.Valid {
			v := int(slot.Int64)
			c.Slot = &v
		}
		c.Members = []ConsistMember{}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range out {
		members, err := s.consistMembers(out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Members = members
	}
	return out, nil
}

func (s *Store) consistMembers(id int64) ([]ConsistMember, error) {
	rows, err := s.DB.Query(
		`SELECT addr, invert FROM consist_members WHERE consist_id = ? ORDER BY pos`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	members := []ConsistMember{}
	for rows.Next() {
		var m ConsistMember
		if err := rows.Scan(&m.Addr, &m.Invert); err != nil {
			return nil, err
		}
		members = append(members, m)
	}
	return members, rows.Err()
}

// PutConsist creates or replaces a double header, members and all.
func (s *Store) PutConsist(c Consist) (Consist, error) {
	if len(c.Members) < 2 {
		return Consist{}, fmt.Errorf("eine Doppeltraktion braucht mindestens zwei Loks")
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return Consist{}, err
	}
	defer tx.Rollback()

	now := time.Now().UTC().Format(time.RFC3339)
	var slot any
	if c.Slot != nil {
		slot = *c.Slot
	}
	if c.ID == 0 {
		res, err := tx.Exec(
			`INSERT INTO consists (name, slot, updated_at) VALUES (?, ?, ?)`, c.Name, slot, now)
		if err != nil {
			return Consist{}, err
		}
		if c.ID, err = res.LastInsertId(); err != nil {
			return Consist{}, err
		}
	} else {
		if _, err := tx.Exec(
			`UPDATE consists SET name = ?, slot = ?, updated_at = ? WHERE id = ?`,
			c.Name, slot, now, c.ID); err != nil {
			return Consist{}, err
		}
		if _, err := tx.Exec(`DELETE FROM consist_members WHERE consist_id = ?`, c.ID); err != nil {
			return Consist{}, err
		}
	}
	for pos, m := range c.Members {
		if _, err := tx.Exec(
			`INSERT INTO consist_members (consist_id, pos, addr, invert) VALUES (?, ?, ?, ?)`,
			c.ID, pos, m.Addr, m.Invert); err != nil {
			return Consist{}, err
		}
	}
	return c, tx.Commit()
}

// DeleteConsist removes a double header.
func (s *Store) DeleteConsist(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM consists WHERE id = ?`, id)
	return err
}

// --- controllers -------------------------------------------------------------

// Controller is one of the five cabs. The name is what the operator calls
// it — "Garten", "Bahnhof" — and it is shown wherever the number alone
// would be unhelpful.
type Controller struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Controllers returns the named cabs; unnamed ones are simply absent.
func (s *Store) Controllers() ([]Controller, error) {
	rows, err := s.DB.Query(`SELECT id, name FROM controllers ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Controller{}
	for rows.Next() {
		var c Controller
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// PutController names a cab. An empty name removes the entry, so clearing
// the field falls back to plain numbering.
func (s *Store) PutController(c Controller) error {
	if c.Name == "" {
		_, err := s.DB.Exec(`DELETE FROM controllers WHERE id = ?`, c.ID)
		return err
	}
	_, err := s.DB.Exec(
		`INSERT INTO controllers (id, name, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET name = excluded.name, updated_at = excluded.updated_at`,
		c.ID, c.Name, time.Now().UTC().Format(time.RFC3339))
	return err
}
