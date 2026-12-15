package media

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func encode(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Ein breites Bild wird mittig quadratisch zugeschnitten: links rot, Mitte
// grün, rechts blau — übrig bleibt nur das Grün.
func TestSquareIconCutsTheMiddle(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 300, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 300; x++ {
			c := color.RGBA{0, 255, 0, 255}
			if x < 100 {
				c = color.RGBA{255, 0, 0, 255}
			} else if x >= 200 {
				c = color.RGBA{0, 0, 255, 255}
			}
			src.Set(x, y, c)
		}
	}
	out, err := SquareIcon(encode(t, src), 64, nil)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 64 || b.Dy() != 64 {
		t.Fatalf("Größe %v, erwartet 64×64", b)
	}
	for _, p := range []image.Point{{0, 0}, {63, 63}, {32, 32}} {
		r, g, bl, _ := img.At(p.X, p.Y).RGBA()
		if r != 0 || g>>8 != 255 || bl != 0 {
			t.Errorf("Pixel %v ist %v, erwartet reines Grün", p, img.At(p.X, p.Y))
		}
	}
}

// Für iOS wird Transparenz auf Weiß gelegt.
func TestSquareIconFillsTransparencyWithBackground(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 10, 10)) // vollständig transparent
	out, err := SquareIcon(encode(t, src), 8, color.White)
	if err != nil {
		t.Fatal(err)
	}
	img, _ := png.Decode(bytes.NewReader(out))
	r, g, b, a := img.At(4, 4).RGBA()
	if r>>8 != 255 || g>>8 != 255 || b>>8 != 255 || a>>8 != 255 {
		t.Fatalf("Hintergrund %v, erwartet weiß und deckend", img.At(4, 4))
	}
}

func TestSquareIconRejectsGarbage(t *testing.T) {
	if _, err := SquareIcon([]byte("kein Bild"), 64, nil); err == nil {
		t.Fatal("Text wurde als Bild angenommen")
	}
}
