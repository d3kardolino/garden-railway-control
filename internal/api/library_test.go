package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// file is one entry of an upload or of a zip.
type file struct {
	name string
	data []byte
}

func picture(t *testing.T, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 100, 48))
	for i := range img.Pix {
		img.Pix[i] = shade
	}
	img.Set(0, 0, color.White)
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func zipOf(t *testing.T, files ...file) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(f.data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type importResult struct {
	Imported, Known int
	Error           string
}

func importLibrary(t *testing.T, h http.Handler, files ...file) (int, importResult) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, f := range files {
		w, err := mw.CreateFormFile("file", f.name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(f.data)
	}
	_ = mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/library/import", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var res importResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return rec.Code, res
}

func libraryLabels(t *testing.T, h http.Handler) []string {
	t.Helper()
	var images []struct{ Label, Source string }
	if err := json.Unmarshal(get(t, h, "/api/images").Body.Bytes(), &images); err != nil {
		t.Fatal(err)
	}
	labels := []string{}
	for _, img := range images {
		if img.Source != "library" {
			t.Errorf("%s hat die Herkunft %q", img.Label, img.Source)
		}
		labels = append(labels, img.Label)
	}
	return labels
}

// So sieht die ZIP-Datei von LGB aus: ein Ordner mit PNG-Bildern, die nach
// der Artikelnummer heißen, dazu die Anleitung. Auf dem Mac neu gepackt,
// kommt zu jeder Datei ein versteckter Zwilling hinzu.
func TestLibraryTakesTheZipFromLGB(t *testing.T) {
	h := newLogoServer(t)
	archive := file{"Lokbilder.ZIP", zipOf(t,
		file{"Lokbilder CS 60215 von LGB/", nil},
		file{"Lokbilder CS 60215 von LGB/20011.png", picture(t, 10)},
		file{"Lokbilder CS 60215 von LGB/20121.PNG", picture(t, 20)},
		file{"Lokbilder CS 60215 von LGB/Anleitung.pdf", []byte("%PDF")},
		file{"Lokbilder CS 60215 von LGB/Thumbs.db", []byte("x")},
		file{"Lokbilder CS 60215 von LGB/kaputt.png", []byte("kein Bild")},
		file{"__MACOSX/Lokbilder CS 60215 von LGB/._20011.png", []byte("Mac")},
	)}

	code, res := importLibrary(t, h, archive)
	if code != http.StatusOK || res.Imported != 2 || res.Known != 0 {
		t.Fatalf("erster Import: %d %+v", code, res)
	}
	if got := libraryLabels(t, h); !slices.Equal(got, []string{"20011", "20121"}) {
		t.Fatalf("Bilder: %v", got)
	}

	// Noch einmal dieselbe Datei: nichts kommt doppelt.
	code, res = importLibrary(t, h, archive)
	if code != http.StatusOK || res.Imported != 0 || res.Known != 2 {
		t.Fatalf("zweiter Import: %d %+v", code, res)
	}
	if got := libraryLabels(t, h); len(got) != 2 {
		t.Fatalf("nach dem zweiten Import: %v", got)
	}
}

func TestLibraryTakesUnpackedPictures(t *testing.T) {
	h := newLogoServer(t)
	old, other := picture(t, 10), picture(t, 30)
	if code, res := importLibrary(t, h, file{"20011.png", old}); code != http.StatusOK || res.Imported != 1 {
		t.Fatalf("ein Bild: %d %+v", code, res)
	}

	// Mehrere auf einmal: eines ist schon da, eines heißt gleich, sieht aber
	// anders aus, und eines ist neu.
	code, res := importLibrary(t, h,
		file{"20011.png", old}, file{"20011.png", other}, file{"20121.png", old}, file{"Anleitung.pdf", []byte("%PDF")})
	if code != http.StatusOK || res.Imported != 2 || res.Known != 1 {
		t.Fatalf("mehrere Bilder: %d %+v", code, res)
	}
	if got := libraryLabels(t, h); !slices.Equal(got, []string{"20011", "20011", "20121"}) {
		t.Fatalf("Bilder: %v", got)
	}
}

func TestLibraryExplainsWhatIsWrong(t *testing.T) {
	h := newLogoServer(t)
	for name, c := range map[string]struct {
		files []file
		want  string
	}{
		"keine ZIP":     {[]file{{"Lokbilder.zip", []byte("hallo")}}, "keine lesbare ZIP-Datei"},
		"nur Anleitung": {[]file{{"Anleitung.pdf", []byte("%PDF")}}, "kein Bild"},
		"leere ZIP":     {[]file{{"leer.zip", zipOf(t)}}, "kein Bild"},
		"nichts":        {nil, "kein Bild"},
		"zu groß":       {[]file{{"riesig.zip", make([]byte, maxLibraryBytes+1)}}, "größer als 64 MB"},
	} {
		code, res := importLibrary(t, h, c.files...)
		if code != http.StatusBadRequest || !strings.Contains(res.Error, c.want) {
			t.Errorf("%s: %d %q, erwartet 400 mit %q", name, code, res.Error, c.want)
		}
	}
	if got := libraryLabels(t, h); len(got) != 0 {
		t.Errorf("trotz Fehlern Bilder da: %v", got)
	}
}
