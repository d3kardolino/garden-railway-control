package api

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"strings"

	"github.com/d3kardolino/garden-railway-control/internal/app"
	"github.com/d3kardolino/garden-railway-control/internal/media"
)

// maxLibraryBytes caps one upload. The zip from LGB has 0.3 MB; the rest is
// room for a folder of photographs.
const maxLibraryBytes = 64 << 20

// handleImportLibrary takes pictures for the library as multipart form data:
// the zip from LGB's website just as it was downloaded, or any number of
// pictures at once, for those whose browser unpacked it already.
func (s *Server) handleImportLibrary(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLibraryBytes)
	if err := r.ParseMultipartForm(media.MaxBytes); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			err = fmt.Errorf("die Auswahl ist größer als %d MB", maxLibraryBytes>>20)
		}
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	defer r.MultipartForm.RemoveAll()

	var pictures []app.Picture
	for _, file := range r.MultipartForm.File["file"] {
		if !strings.EqualFold(path.Ext(file.Filename), ".zip") {
			pictures = append(pictures, app.Picture{
				Name: file.Filename,
				Open: func() (io.ReadCloser, error) { return file.Open() },
			})
			continue
		}
		f, err := file.Open()
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		defer f.Close()
		packed, err := picturesInZip(f, file.Size)
		if err != nil {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("%s ist keine lesbare ZIP-Datei", file.Filename))
			return
		}
		pictures = append(pictures, packed...)
	}

	added, known, err := s.Manager.ImportLibrary(pictures)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if added+known == 0 {
		writeErr(w, http.StatusBadRequest, errors.New("darin ist kein Bild (PNG, JPEG oder GIF)"))
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, map[string]int{"imported": added, "known": known})
}

// picturesInZip lists the files of a zip, whatever folder they are in. Files
// starting with a dot are left out: macOS packs such a twin, ._20011.png, next
// to every real one.
func picturesInZip(f multipart.File, size int64) ([]app.Picture, error) {
	zr, err := zip.NewReader(f, size)
	if err != nil {
		return nil, err
	}
	var pictures []app.Picture
	for _, entry := range zr.File {
		name := path.Base(entry.Name)
		if entry.FileInfo().IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		pictures = append(pictures, app.Picture{Name: name, Open: entry.Open})
	}
	return pictures, nil
}
