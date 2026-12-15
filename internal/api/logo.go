package api

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/color"
	"io"
	"net/http"

	"github.com/d3kardolino/garden-railway-control/internal/media"
)

// logoSize is the size the uploaded symbol is stored at. Every symbol the
// browser asks for is derived from it, and 512 is the largest one wanted.
const logoSize = 512

// iconSizes are the files index.html and the web app manifest point to. With
// an uploaded logo they are generated from it; without one the built-in
// files are served unchanged.
var iconSizes = map[string]int{
	"/icon-192.png":         192,
	"/icon-512.png":         512,
	"/apple-touch-icon.png": 180,
}

func (s *Server) routesLogo(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/logo", s.handleGetLogo)
	mux.HandleFunc("GET /api/logo/image", s.handleLogoImage)
	mux.HandleFunc("PUT /api/logo", s.handlePutLogo)
	mux.HandleFunc("DELETE /api/logo", s.handleDeleteLogo)
	for path := range iconSizes {
		mux.HandleFunc("GET "+path, s.handleIcon)
	}
	mux.HandleFunc("GET /icon.svg", s.handleIcon)
}

func (s *Server) logo() ([]byte, bool) {
	st := s.Manager.Store()
	if st == nil {
		return nil, false
	}
	png, ok, err := st.Logo()
	if err != nil || !ok {
		return nil, false
	}
	return png, true
}

func (s *Server) handleGetLogo(w http.ResponseWriter, r *http.Request) {
	_, ok := s.logo()
	writeJSON(w, http.StatusOK, map[string]bool{"custom": ok})
}

// handleLogoImage serves the uploaded symbol itself, for the preview on the
// setup page. It answers 404 while none is set.
func (s *Server) handleLogoImage(w http.ResponseWriter, r *http.Request) {
	png, ok := s.logo()
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeIcon(w, "image/png", png)
}

// handlePutLogo takes one picture as multipart form data, the same way loco
// pictures are uploaded.
func (s *Server) handlePutLogo(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(media.MaxBytes); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, media.MaxBytes+1))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if len(data) > media.MaxBytes {
		writeErr(w, http.StatusBadRequest, fmt.Errorf("Bild ist größer als %d MB", media.MaxBytes>>20))
		return
	}
	png, err := media.SquareIcon(data, logoSize, nil)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.Manager.Store().SetLogo(png); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "logoChanged"})
	writeJSON(w, http.StatusOK, map[string]bool{"custom": true})
}

func (s *Server) handleDeleteLogo(w http.ResponseWriter, r *http.Request) {
	if err := s.Manager.Store().DeleteLogo(); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	s.Hub.Broadcast(map[string]any{"type": "logoChanged"})
	writeJSON(w, http.StatusOK, map[string]bool{"custom": false})
}

// handleIcon answers the paths the page and the manifest ask for. With an
// uploaded logo it derives the symbol from it; otherwise it hands the
// request to the built-in files.
func (s *Server) handleIcon(w http.ResponseWriter, r *http.Request) {
	png, ok := s.logo()
	if !ok {
		if s.Static != nil {
			s.Static.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
		return
	}

	if r.URL.Path == "/icon.svg" {
		// The page links the favicon as SVG. Wrapping the picture keeps that
		// link valid without touching index.html.
		svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+
			`<image width="%d" height="%d" href="data:image/png;base64,%s"/></svg>`,
			logoSize, logoSize, logoSize, logoSize, logoSize, logoSize,
			base64.StdEncoding.EncodeToString(png))
		writeIcon(w, "image/svg+xml", []byte(svg))
		return
	}

	size := iconSizes[r.URL.Path]
	var bg color.Color
	if r.URL.Path == "/apple-touch-icon.png" {
		// iOS shows transparent parts of a home screen symbol as black.
		bg = color.White
	}
	out := png
	if size != logoSize || bg != nil {
		var err error
		if out, err = media.SquareIcon(png, size, bg); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
	}
	writeIcon(w, "image/png", out)
}

// writeIcon sends a symbol that may change at any time, so browsers must ask
// again instead of keeping an old one.
func writeIcon(w http.ResponseWriter, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.Copy(w, bytes.NewReader(data))
}
