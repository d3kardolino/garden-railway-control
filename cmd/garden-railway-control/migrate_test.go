package main

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// An installation from before the renaming keeps everything: the folder
// moves, the database inside gets its new name, its side files go along,
// and pictures and other files stay where they were relative to the folder.
func TestAnOldInstallationMovesOnce(t *testing.T) {
	base := t.TempDir()
	old, dir := filepath.Join(base, legacyDir), filepath.Join(base, appDir)
	write(t, filepath.Join(old, legacyDB), "datenbank")
	write(t, filepath.Join(old, legacyDB+"-wal"), "wal")
	write(t, filepath.Join(old, "images", "lok.jpg"), "bild")
	write(t, filepath.Join(old, "sicherung.db"), "kopie")

	if err := moveLegacyDir(old, dir); err != nil {
		t.Fatal(err)
	}
	if err := moveLegacyDB(dir); err != nil {
		t.Fatal(err)
	}

	if exists(old) {
		t.Error("old folder still there")
	}
	if got := read(t, filepath.Join(dir, dbFile)); got != "datenbank" {
		t.Errorf("database = %q", got)
	}
	if got := read(t, filepath.Join(dir, dbFile+"-wal")); got != "wal" {
		t.Errorf("WAL = %q", got)
	}
	if exists(filepath.Join(dir, legacyDB)) || exists(filepath.Join(dir, legacyDB+"-wal")) {
		t.Error("old database names still there")
	}
	if got := read(t, filepath.Join(dir, "images", "lok.jpg")); got != "bild" {
		t.Errorf("picture = %q", got)
	}
	if got := read(t, filepath.Join(dir, "sicherung.db")); got != "kopie" {
		t.Errorf("other file = %q", got)
	}

	// A second start finds nothing more to do.
	if err := moveLegacyDir(old, dir); err != nil {
		t.Fatal(err)
	}
	if err := moveLegacyDB(dir); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, dbFile)); got != "datenbank" {
		t.Errorf("database after second start = %q", got)
	}
}

// Once the new folder exists it is the one in use, and an old folder that
// turns up next to it, say from starting an old binary, is left alone.
func TestTheNewFolderWins(t *testing.T) {
	base := t.TempDir()
	old, dir := filepath.Join(base, legacyDir), filepath.Join(base, appDir)
	write(t, filepath.Join(old, legacyDB), "alt")
	write(t, filepath.Join(dir, dbFile), "neu")

	if err := moveLegacyDir(old, dir); err != nil {
		t.Fatal(err)
	}
	if err := moveLegacyDB(dir); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, dbFile)); got != "neu" {
		t.Errorf("database = %q", got)
	}
	if got := read(t, filepath.Join(old, legacyDB)); got != "alt" {
		t.Errorf("old database = %q", got)
	}
}

// A fresh installation has nothing to move and gets no stray files.
func TestAFreshInstallationMovesNothing(t *testing.T) {
	base := t.TempDir()
	old, dir := filepath.Join(base, legacyDir), filepath.Join(base, appDir)
	if err := moveLegacyDir(old, dir); err != nil {
		t.Fatal(err)
	}
	if exists(dir) || exists(old) {
		t.Error("a folder appeared out of nothing")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := moveLegacyDB(dir); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(dir, dbFile)) {
		t.Error("a database appeared out of nothing")
	}
}

// With -data pointing elsewhere, only the database inside
// that folder is renamed.
func TestAnExplicitFolderKeepsItsPlace(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, legacyDB), "eigener ordner")
	if err := moveLegacyDB(dir); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(dir, dbFile)); got != "eigener ordner" {
		t.Errorf("database = %q", got)
	}
}
