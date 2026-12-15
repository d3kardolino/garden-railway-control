package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/d3kardolino/garden-railway-control/internal/media"
	"github.com/d3kardolino/garden-railway-control/internal/store"
)

func (s *Server) routesRoster(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/roster", s.handleRoster)
	mux.HandleFunc("PUT /api/locos/{addr}", s.handlePutLoco)
	mux.HandleFunc("GET /api/images", s.handleImages)
	mux.HandleFunc("POST /api/images", s.handleUploadImage)
	mux.HandleFunc("DELETE /api/images/{id}", s.handleDeleteImage)
	mux.HandleFunc("GET /api/images/{id}/file", s.handleImageFile)
	mux.HandleFunc("POST /api/library/import", s.handleImportLibrary)
	mux.HandleFunc("DELETE /api/library", s.handleClearLibrary)
	mux.HandleFunc("PUT /api/controllers/{id}", s.handlePutController)
	mux.HandleFunc("PUT /api/consists", s.handlePutConsist)
	mux.HandleFunc("DELETE /api/consists/{id}", s.handleDeleteConsist)
}

// handleRoster returns everything the setup pages and the cab need to render
// a loco: names, pictures and the stored double headers.
func (s *Server) handleRoster(w http.ResponseWriter, r *http.Request) {
	st := s.Manager.Store()
	if st == nil {
		writeErr(w, http.StatusServiceUnavailable, fmt.Errorf("keine Datenablage"))
		return
	}
	locos, err := st.Locos()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	consists, err := st.Consists()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	images, err := st.Images()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	controllers, err := st.Controllers()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	areas, err := st.AllAreas()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	controllerAreas, err := st.ControllerAreas()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"locos":           locos,
		"consists":        consists,
		"images":          images,
		"controllers":     controllers,
		"areas":           areas,
		"controllerAreas": controllerAreas,
	})
}

func (s *Server) handlePutLoco(w http.ResponseWriter, r *http.Request) {
	addr, err := strconv.Atoi(r.PathValue("addr"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	caps := s.Manager.Capabilities()
	if addr < caps.MinLocoAddr || addr > caps.MaxLocoAddr {
		writeErr(w, http.StatusBadRequest, fmt.Errorf(
			"Lokadresse %d liegt außerhalb von %d..%d", addr, caps.MinLocoAddr, caps.MaxLocoAddr))
		return
	}

	var body struct {
		Name    string `json:"name"`
		ImageID string `json:"imageId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	loco := store.Loco{Addr: addr, Name: strings.TrimSpace(body.Name), ImageID: body.ImageID}
	if err := s.Manager.Store().PutLoco(loco); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, loco)
}

func (s *Server) handleImages(w http.ResponseWriter, r *http.Request) {
	images, err := s.Manager.Store().Images()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, images)
}

// handleUploadImage takes one picture as multipart form data.
func (s *Server) handleUploadImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(media.MaxBytes); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	defer file.Close()

	id := media.NewID()
	width, height, err := s.Manager.Media.Save(id, file)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}

	label := strings.TrimSpace(r.FormValue("label"))
	if label == "" {
		label = strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
	}
	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	img := store.Image{
		ID: id, Filename: header.Filename, ContentType: contentType,
		Source: store.SourceUpload, Label: label, Width: width, Height: height,
	}
	if err := s.Manager.Store().PutImage(img); err != nil {
		_ = s.Manager.Media.Delete(id)
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, img)
}

func (s *Server) handleDeleteImage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.Manager.Store().DeleteImage(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.Manager.Media.Delete(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// handleImageFile serves the picture bytes. Identifiers are unique per
// upload, so the file at a given URL never changes and may be cached hard.
func (s *Server) handleImageFile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	img, ok, err := s.Manager.Store().Image(id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	f, err := s.Manager.Media.Open(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	if _, err := io.Copy(w, f); err != nil {
		return
	}
}

func (s *Server) handleImportLibrary(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Dir string `json:"dir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	n, err := s.Manager.ImportLibrary(body.Dir)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, map[string]int{"imported": n})
}

func (s *Server) handleClearLibrary(w http.ResponseWriter, r *http.Request) {
	n, err := s.Manager.ClearLibrary()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, map[string]int{"removed": n})
}

// ControllerCount is how many cabs the app offers, matching the page plan.
const ControllerCount = 5

func (s *Server) handlePutController(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > ControllerCount {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("Steuerung %s gibt es nicht", r.PathValue("id")))
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	c := store.Controller{ID: id, Name: strings.TrimSpace(body.Name)}
	if err := s.Manager.Store().PutController(c); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handlePutConsist(w http.ResponseWriter, r *http.Request) {
	var c store.Consist
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	saved, err := s.Manager.Store().PutConsist(c)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteConsist(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Manager.Store().DeleteConsist(id); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "rosterChanged"})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
