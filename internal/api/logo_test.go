package api

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d3kardolino/garden-railway-control/internal/app"
	"github.com/d3kardolino/garden-railway-control/internal/hub"
	"github.com/d3kardolino/garden-railway-control/internal/media"
	"github.com/d3kardolino/garden-railway-control/internal/state"
	"github.com/d3kardolino/garden-railway-control/internal/store"
)

func newLogoServer(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.DB.Close() })
	pics, err := media.New(filepath.Join(dir, "images"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := app.New(st, pics, state.New())
	if err != nil {
		t.Fatal(err)
	}
	builtIn := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("eingebaut"))
	})
	s := &Server{Manager: m, Hub: hub.New(), Static: builtIn}
	return s.Routes()
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestLogoUploadReplacesTheSymbols(t *testing.T) {
	h := newLogoServer(t)

	// Ohne Logo kommen die eingebauten Dateien.
	if rec := get(t, h, "/icon-192.png"); rec.Body.String() != "eingebaut" {
		t.Fatalf("ohne Logo: %q", rec.Body.String())
	}

	src := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			src.Set(x, y, color.RGBA{200, 0, 0, 255})
		}
	}
	var pic bytes.Buffer
	_ = png.Encode(&pic, src)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "logo.png")
	_, _ = fw.Write(pic.Bytes())
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPut, "/api/logo", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Hochladen: %d %s", rec.Code, rec.Body.String())
	}

	for path, size := range iconSizes {
		rec := get(t, h, path)
		img, err := png.Decode(rec.Body)
		if err != nil {
			t.Fatalf("%s ist kein PNG: %v", path, err)
		}
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Errorf("%s: %v, erwartet %d×%d", path, b, size, size)
		}
		if rec.Header().Get("Cache-Control") != "no-cache" {
			t.Errorf("%s darf nicht dauerhaft gecacht werden", path)
		}
	}
	if rec := get(t, h, "/icon.svg"); !strings.Contains(rec.Body.String(), "data:image/png;base64,") {
		t.Fatalf("SVG ohne eingebettetes Bild: %q", rec.Body.String())
	}

	// Zurücksetzen bringt die eingebauten Dateien zurück.
	del := httptest.NewRecorder()
	h.ServeHTTP(del, httptest.NewRequest(http.MethodDelete, "/api/logo", nil))
	if del.Code != http.StatusOK {
		t.Fatalf("Zurücksetzen: %d", del.Code)
	}
	if rec := get(t, h, "/apple-touch-icon.png"); rec.Body.String() != "eingebaut" {
		t.Fatalf("nach dem Zurücksetzen: %q", rec.Body.String())
	}
	if rec := get(t, h, "/api/logo/image"); rec.Code != http.StatusNotFound {
		t.Fatalf("Vorschau ohne Logo: %d", rec.Code)
	}
}

func TestLogoRejectsSomethingThatIsNoPicture(t *testing.T) {
	h := newLogoServer(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, _ := mw.CreateFormFile("file", "notiz.txt")
	_, _ = fw.Write([]byte("hallo"))
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPut, "/api/logo", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Text wurde angenommen: %d", rec.Code)
	}
}
