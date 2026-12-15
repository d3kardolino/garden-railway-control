// Package store is the SQLite-backed persistence layer. One file holds the
// whole installation, so a backup is a file copy.
package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	_ "modernc.org/sqlite"
)

// Store wraps the database handle.
type Store struct {
	DB *sql.DB
}

// Open opens (and if needed creates) the database at path and migrates it.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	// One writer at a time keeps SQLite happy and is plenty for a layout.
	db.SetMaxOpenConns(1)
	s := &Store{DB: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("Migration fehlgeschlagen: %w", err)
	}
	return s, nil
}

// Close releases the database.
func (s *Store) Close() error { return s.DB.Close() }

// migrations are applied in order; the database remembers how far it got in
// SQLite's own user_version pragma.
var migrations = []string{
	`CREATE TABLE IF NOT EXISTS settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`,

	`CREATE TABLE images (
		id           TEXT PRIMARY KEY,
		filename     TEXT NOT NULL,
		content_type TEXT NOT NULL,
		-- 'library' for the LGB catalogue silhouettes, 'upload' for the
		-- operator's own photographs.
		source       TEXT NOT NULL,
		label        TEXT NOT NULL,
		width        INTEGER NOT NULL DEFAULT 0,
		height       INTEGER NOT NULL DEFAULT 0,
		created_at   TEXT NOT NULL
	);
	CREATE TABLE locos (
		addr       INTEGER PRIMARY KEY,
		name       TEXT NOT NULL,
		image_id   TEXT REFERENCES images(id) ON DELETE SET NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE consists (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		name       TEXT NOT NULL,
		-- Slot in the central, where the MZS keeps its handful of stored
		-- double headers; null for combinations that exist only here.
		slot       INTEGER,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE consist_members (
		consist_id INTEGER NOT NULL REFERENCES consists(id) ON DELETE CASCADE,
		pos        INTEGER NOT NULL,
		addr       INTEGER NOT NULL,
		invert     INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (consist_id, pos)
	)`,

	`CREATE TABLE controllers (
		id         INTEGER PRIMARY KEY,
		name       TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,

	`CREATE TABLE track_plans (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		name       TEXT NOT NULL,
		cols       INTEGER NOT NULL,
		rows       INTEGER NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE track_tiles (
		plan_id  INTEGER NOT NULL REFERENCES track_plans(id) ON DELETE CASCADE,
		x        INTEGER NOT NULL,
		y        INTEGER NOT NULL,
		kind     TEXT NOT NULL,
		-- Quarter turns clockwise, 0 to 3.
		rotation INTEGER NOT NULL DEFAULT 0,
		-- Solenoid address for turnouts and signals; 0 means unassigned.
		address  INTEGER NOT NULL DEFAULT 0,
		-- Swaps what the diagram shows against what the decoder reports,
		-- for a turnout wired the other way round.
		invert   INTEGER NOT NULL DEFAULT 0,
		label    TEXT NOT NULL DEFAULT '',
		PRIMARY KEY (plan_id, x, y)
	);
	CREATE TABLE track_areas (
		id      INTEGER PRIMARY KEY AUTOINCREMENT,
		plan_id INTEGER NOT NULL REFERENCES track_plans(id) ON DELETE CASCADE,
		name    TEXT NOT NULL,
		x       INTEGER NOT NULL,
		y       INTEGER NOT NULL,
		w       INTEGER NOT NULL,
		h       INTEGER NOT NULL
	);
	-- Which area each of a cab's three interlocking keys opens.
	CREATE TABLE controller_areas (
		controller INTEGER NOT NULL,
		slot       INTEGER NOT NULL,
		area_id    INTEGER REFERENCES track_areas(id) ON DELETE SET NULL,
		PRIMARY KEY (controller, slot)
	)`,

	// Dreiwegweichen und Kreuzungsweichen haben zwei Antriebe, also zwei
	// Adressen auf einer Kachel.
	`ALTER TABLE track_tiles ADD COLUMN address2 INTEGER NOT NULL DEFAULT 0;
	 ALTER TABLE track_tiles ADD COLUMN invert2 INTEGER NOT NULL DEFAULT 0`,

	// Wer von der anderen Seite der Anlage auf den Plan schaut, will ihn
	// gedreht sehen — je Steuerung und Taste.
	`ALTER TABLE controller_areas ADD COLUMN rotation INTEGER NOT NULL DEFAULT 0`,

	// Entkuppler, die nach einer Weile von selbst in Ruhe zurückgehen.
	`ALTER TABLE track_tiles ADD COLUMN auto_reset INTEGER NOT NULL DEFAULT 0;
	 ALTER TABLE track_tiles ADD COLUMN reset_seconds INTEGER NOT NULL DEFAULT 30`,
}

func (s *Store) migrate() error {
	var version int
	if err := s.DB.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		// All or nothing: a migration that creates several tables must not
		// leave half of them behind when one statement is wrong, or the
		// next attempt fails on "table already exists". SQLite can roll
		// back schema changes, so a transaction does the job.
		tx, err := s.DB.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("Migration %d: %w", i+1, err)
		}
		// PRAGMA does not take a parameter placeholder.
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("Migration %d: %w", i+1, err)
		}
	}
	return nil
}

// GetJSON reads a settings value. The bool reports whether the key existed.
func (s *Store) GetJSON(key string, v any) (bool, error) {
	var raw string
	err := s.DB.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&raw)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := json.Unmarshal([]byte(raw), v); err != nil {
		return false, err
	}
	return true, nil
}

// SetJSON writes a settings value.
func (s *Store) SetJSON(key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, string(raw))
	return err
}
