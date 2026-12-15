package api

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/d3kardolino/garden-railway-control/internal/app"
	"github.com/d3kardolino/garden-railway-control/internal/config"
	"github.com/d3kardolino/garden-railway-control/internal/store"
)

func (s *Server) routesBundle(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/export", s.handleExport)
	mux.HandleFunc("POST /api/import", s.handleImport)
}

const bundleEntry = "einrichtung.json"
const bundleImages = "bilder/"

// handleExport packs the whole setup into a zip: one JSON file with every
// table, and the picture files beside it. A plain JSON file would have to
// carry the images as base64 and grow by a third for nothing.
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	st := s.Manager.Store()
	if st == nil {
		writeErr(w, http.StatusServiceUnavailable, fmt.Errorf("keine Datenbank"))
		return
	}
	bundle, err := st.Export()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}

	name := fmt.Sprintf("garden-railway-control-einrichtung-%s.zip", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)

	zw := zip.NewWriter(w)
	defer zw.Close()

	entry, err := zw.Create(bundleEntry)
	if err != nil {
		return
	}
	enc := json.NewEncoder(entry)
	enc.SetIndent("", "  ")
	if err := enc.Encode(bundle); err != nil {
		return
	}

	// Ein Bild, dessen Datei fehlt, darf den Export nicht abbrechen: Der
	// Rest der Einrichtung ist mehr wert als die Vollständigkeit.
	for _, img := range bundle.Images {
		f, err := s.Manager.Media.Open(img.ID)
		if err != nil {
			continue
		}
		dst, err := zw.Create(bundleImages + img.ID)
		if err == nil {
			_, _ = io.Copy(dst, f)
		}
		f.Close()
	}
}

// handleImport restores a setup from such a zip. The body is the file
// itself; the query decides whether the connection settings come along.
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	st := s.Manager.Store()
	if st == nil {
		writeErr(w, http.StatusServiceUnavailable, fmt.Errorf("keine Datenbank"))
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	zr, err := zip.NewReader(strings.NewReader(string(body)), int64(len(body)))
	if err != nil {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("das ist keine Sicherungsdatei: %w", err))
		return
	}

	var bundle store.Bundle
	found := false
	for _, f := range zr.File {
		if f.Name != bundleEntry {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		err = json.NewDecoder(rc).Decode(&bundle)
		rc.Close()
		if err != nil {
			writeErr(w, http.StatusBadRequest, fmt.Errorf("die Sicherung ist beschädigt: %w", err))
			return
		}
		found = true
		break
	}
	if !found {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("in der Datei fehlt %s", bundleEntry))
		return
	}

	// Erst die Datenbank, dann die Bilder: Schlägt der Import fehl, ist
	// nichts angefasst, und auf dem Weg dorthin wird keine Datei gelöscht.
	withSettings := r.URL.Query().Get("settings") == "1"
	if err := st.Import(bundle, withSettings); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}

	restored := 0
	for _, f := range zr.File {
		id, ok := strings.CutPrefix(f.Name, bundleImages)
		if !ok || id == "" || strings.Contains(id, "/") || path.Base(id) != id {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		if _, _, err := s.Manager.Media.Save(id, rc); err == nil {
			restored++
		}
		rc.Close()
	}

	if withSettings {
		// Die Verbindung muss mit den wiederhergestellten Werten neu
		// aufgebaut werden, sonst läuft sie weiter auf den alten.
		cfg := config.Default()
		if _, err := st.GetJSON(app.SettingsKeyConnection, &cfg); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		if err := s.Manager.Apply(cfg); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	s.Hub.Broadcast(map[string]any{"type": "trackPlansChanged"})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"loks":        len(bundle.Locos),
		"gleisplaene": len(bundle.TrackPlans),
		"bilder":      restored,
	})
}
