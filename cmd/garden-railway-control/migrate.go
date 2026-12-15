package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

// Until December 2026 the application was called MZS-Control: its data
// folder was "mzs-control" and the database in it "mzs.db". The first start
// under the new name moves both, once, so an existing installation keeps its
// track plans, locomotives and pictures.
const (
	appDir    = "garden-railway-control"
	dbFile    = "garden-railway-control.db"
	legacyDir = "mzs-control"
	legacyDB  = "mzs.db"
)

// legacyDataDir is where the earlier name kept its data by default, or ""
// if the system has no config directory.
func legacyDataDir() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, legacyDir)
	}
	return ""
}

// moveLegacyDir renames the old data folder to dir, provided the old one
// exists and dir does not yet: once dir exists, it is the one in use.
func moveLegacyDir(old, dir string) error {
	if old == "" || exists(dir) || !isDir(old) {
		return nil
	}
	if err := os.Rename(old, dir); err != nil {
		return fmt.Errorf("Datenordner %s ließ sich nicht nach %s umbenennen: %w", old, dir, err)
	}
	log.Printf("Datenordner umgezogen: %s → %s", old, dir)
	return nil
}

// moveLegacyDB renames the database of the earlier name inside dir. SQLite's
// side files go first and the database itself last, so a start that fails
// halfway simply finishes the move the next time.
func moveLegacyDB(dir string) error {
	from, to := filepath.Join(dir, legacyDB), filepath.Join(dir, dbFile)
	if exists(to) || !exists(from) {
		return nil
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal", ""} {
		if !exists(from + suffix) {
			continue
		}
		if err := os.Rename(from+suffix, to+suffix); err != nil {
			return fmt.Errorf("Datenbank %s ließ sich nicht umbenennen: %w", from+suffix, err)
		}
	}
	log.Printf("Datenbank umbenannt: %s → %s", legacyDB, dbFile)
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
