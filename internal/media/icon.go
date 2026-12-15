package media

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
)

// SquareIcon turns any picture into a square PNG of size×size pixels, the
// way an app icon needs it: the middle of a wide or tall picture is cut out,
// then scaled. Shrinking averages every source pixel that falls into a target
// pixel, so a large photo does not turn into noise.
//
// With a background colour the result is opaque, which iOS wants for the
// home screen symbol; it would show transparent parts as black. Without one
// transparency is kept.
func SquareIcon(data []byte, size int, background color.Color) ([]byte, error) {
	if size < 1 || size > 1024 {
		return nil, fmt.Errorf("ungültige Symbolgröße %d", size)
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("das ist kein lesbares Bild (PNG, JPEG oder GIF): %w", err)
	}

	b := src.Bounds()
	side := min(b.Dx(), b.Dy())
	if side < 1 {
		return nil, fmt.Errorf("das Bild ist leer")
	}
	x0 := b.Min.X + (b.Dx()-side)/2
	y0 := b.Min.Y + (b.Dy()-side)/2

	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	var bgR, bgG, bgB, bgA uint32
	if background != nil {
		bgR, bgG, bgB, bgA = background.RGBA()
	}

	for dy := 0; dy < size; dy++ {
		sy0 := y0 + dy*side/size
		sy1 := max(y0+(dy+1)*side/size, sy0+1)
		for dx := 0; dx < size; dx++ {
			sx0 := x0 + dx*side/size
			sx1 := max(x0+(dx+1)*side/size, sx0+1)

			// Premultiplied sums, as color.RGBA returns them.
			var r, g, bl, a, n uint64
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					bl += uint64(cb)
					a += uint64(ca)
					n++
				}
			}
			pr, pg, pb, pa := uint32(r/n), uint32(g/n), uint32(bl/n), uint32(a/n)
			if background != nil {
				// Source over background, both premultiplied.
				inv := 0xffff - pa
				pr += bgR * inv / 0xffff
				pg += bgG * inv / 0xffff
				pb += bgB * inv / 0xffff
				pa += bgA * inv / 0xffff
			}
			dst.SetRGBA(dx, dy, color.RGBA{
				R: uint8(pr >> 8), G: uint8(pg >> 8), B: uint8(pb >> 8), A: uint8(pa >> 8),
			})
		}
	}

	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
