package module

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
)

// tinyQR encodes a short URL as a minimal monochrome placeholder PNG (not a real QR).
// For production QR login use a proper encoder; this keeps zero third-party deps.
func encodeQRPlaceholder(content string, size int) ([]byte, error) {
	if size < 64 {
		size = 64
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	// white background
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.White)
		}
	}
	// deterministic pattern from content bytes
	h := []byte(content)
	cell := size / 16
	if cell < 2 {
		cell = 2
	}
	for i := 0; i < 16; i++ {
		for j := 0; j < 16; j++ {
			b := h[(i*16+j)%len(h)]
			if b%2 == 0 {
				continue
			}
			for dy := 0; dy < cell; dy++ {
				for dx := 0; dx < cell; dx++ {
					x := j*cell + dx
					y := i*cell + dy
					if x < size && y < size {
						img.Set(x, y, color.Black)
					}
				}
			}
		}
	}
	// finder-like corners
	drawFinder(img, 2, 2, cell)
	drawFinder(img, size-2-cell*3, 2, cell)
	drawFinder(img, 2, size-2-cell*3, cell)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawFinder(img *image.RGBA, ox, oy, cell int) {
	for y := 0; y < cell*3; y++ {
		for x := 0; x < cell*3; x++ {
			border := x < cell || y < cell || x >= cell*2 || y >= cell*2
			inner := x >= cell && x < cell*2 && y >= cell && y < cell*2
			if border || inner {
				img.Set(ox+x, oy+y, color.Black)
			}
		}
	}
}

func qrDataURL(content string) string {
	png, err := encodeQRPlaceholder(content, 256)
	if err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
}