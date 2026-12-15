package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d3kardolino/garden-railway-control/internal/media"
	"github.com/d3kardolino/garden-railway-control/internal/store"
)

// libraryExtensions are the picture formats the browser will display.
var libraryExtensions = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
}

// ImportLibrary copies every picture in dir into the library. The LGB
// catalogue silhouettes (68x48 up to 137x48 pixels, one per article number)
// are what this is for; the article number becomes the label.
//
// Importing the same folder twice adds the pictures again, so the caller
// decides when it runs — there is no reliable identity to deduplicate on.
func (m *Manager) ImportLibrary(dir string) (int, error) {
	if m.store == nil || m.Media == nil {
		return 0, fmt.Errorf("keine Datenablage verfügbar")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		contentType, ok := libraryExtensions[ext]
		if !ok {
			continue
		}

		f, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			return count, err
		}
		id := media.NewID()
		width, height, err := m.Media.Save(id, f)
		f.Close()
		if err != nil {
			// One unreadable file must not abort the whole import.
			continue
		}
		img := store.Image{
			ID:          id,
			Filename:    e.Name(),
			ContentType: contentType,
			Source:      store.SourceLibrary,
			Label:       strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())),
			Width:       width,
			Height:      height,
		}
		if err := m.store.PutImage(img); err != nil {
			_ = m.Media.Delete(id)
			return count, err
		}
		count++
	}
	return count, nil
}

// ClearLibrary removes every catalogue picture, bytes and all, so a botched
// import can be undone.
func (m *Manager) ClearLibrary() (int, error) {
	images, err := m.store.Images()
	if err != nil {
		return 0, err
	}
	count := 0
	for _, img := range images {
		if img.Source != store.SourceLibrary {
			continue
		}
		if err := m.store.DeleteImage(img.ID); err != nil {
			return count, err
		}
		_ = m.Media.Delete(img.ID)
		count++
	}
	return count, nil
}
