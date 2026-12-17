package app

import (
	"bytes"
	"fmt"
	"io"
	"path"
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

// Picture is one file offered to the library.
type Picture struct {
	Name string
	Open func() (io.ReadCloser, error)
}

// ImportLibrary adds pictures to the library. The LGB catalogue silhouettes
// (68x48 up to 137x48 pixels, one per article number) are what this is for;
// the article number becomes the label.
//
// Files that are no pictures are passed over, because the zip from LGB holds
// a manual as well. A picture that is there already, with the same name and
// the same bytes, counts as known and is not added a second time.
func (m *Manager) ImportLibrary(pictures []Picture) (added, known int, err error) {
	if m.store == nil || m.Media == nil {
		return 0, 0, fmt.Errorf("keine Datenablage verfügbar")
	}
	images, err := m.store.Images()
	if err != nil {
		return 0, 0, err
	}
	ids := map[string][]string{} // by file name
	for _, img := range images {
		if img.Source == store.SourceLibrary {
			ids[img.Filename] = append(ids[img.Filename], img.ID)
		}
	}

	for _, p := range pictures {
		ext := path.Ext(p.Name)
		contentType, ok := libraryExtensions[strings.ToLower(ext)]
		if !ok {
			continue
		}
		// One unreadable file must not abort the whole import.
		data, err := p.read()
		if err != nil {
			continue
		}
		if m.hasPicture(ids[p.Name], data) {
			known++
			continue
		}
		id := media.NewID()
		width, height, err := m.Media.Save(id, bytes.NewReader(data))
		if err != nil {
			continue
		}
		img := store.Image{
			ID:          id,
			Filename:    p.Name,
			ContentType: contentType,
			Source:      store.SourceLibrary,
			Label:       strings.TrimSuffix(p.Name, ext),
			Width:       width,
			Height:      height,
		}
		if err := m.store.PutImage(img); err != nil {
			_ = m.Media.Delete(id)
			return added, known, err
		}
		ids[p.Name] = append(ids[p.Name], id)
		added++
	}
	return added, known, nil
}

// read returns the bytes of a picture. One byte more than allowed is enough
// for media.Store to turn an oversized file away.
func (p Picture) read() ([]byte, error) {
	f, err := p.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, media.MaxBytes+1))
}

// hasPicture reports whether one of the stored pictures holds these bytes.
func (m *Manager) hasPicture(ids []string, data []byte) bool {
	for _, id := range ids {
		f, err := m.Media.Open(id)
		if err != nil {
			continue
		}
		have, err := io.ReadAll(f)
		f.Close()
		if err == nil && bytes.Equal(have, data) {
			return true
		}
	}
	return false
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
