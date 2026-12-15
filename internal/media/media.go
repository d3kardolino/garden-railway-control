// Package media stores loco pictures as files next to the database. The
// metadata lives in SQLite; only the bytes are here.
package media

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"

	// Registered so DecodeConfig can read the formats a browser will show.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// MaxBytes caps an upload. Loco pictures are small; anything larger is a
// mistake, and the limit keeps a stray video out of the data directory.
const MaxBytes = 8 << 20

// Store holds the picture files.
type Store struct {
	dir string
}

// New prepares the picture directory.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

// NewID returns a fresh identifier for a picture.
func NewID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // the OS random source failing is not a recoverable state
	}
	return hex.EncodeToString(b[:])
}

func (s *Store) path(id string) string { return filepath.Join(s.dir, id) }

// Save writes a picture and reports its pixel size. Reading is capped at
// MaxBytes, and an oversized or undecodable file leaves nothing behind.
func (s *Store) Save(id string, r io.Reader) (width, height int, err error) {
	if !validID(id) {
		return 0, 0, fmt.Errorf("ungültige Bild-Kennung")
	}
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return 0, 0, err
	}
	if len(data) > MaxBytes {
		return 0, 0, fmt.Errorf("Bild ist größer als %d MB", MaxBytes>>20)
	}
	cfg, _, err := image.DecodeConfig(strings.NewReader(string(data)))
	if err != nil {
		return 0, 0, fmt.Errorf("das ist kein lesbares Bild (PNG, JPEG oder GIF): %w", err)
	}
	if err := os.WriteFile(s.path(id), data, 0o644); err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}

// Open returns the stored bytes.
func (s *Store) Open(id string) (*os.File, error) {
	if !validID(id) {
		return nil, fmt.Errorf("ungültige Bild-Kennung")
	}
	return os.Open(s.path(id))
}

// Delete removes a picture file. A missing file is not an error.
func (s *Store) Delete(id string) error {
	if !validID(id) {
		return fmt.Errorf("ungültige Bild-Kennung")
	}
	err := os.Remove(s.path(id))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// validID keeps anything that is not a plain hex identifier away from the
// filesystem: these values arrive from HTTP requests.
func validID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
		default:
			return false
		}
	}
	return true
}
