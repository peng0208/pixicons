package pixicons

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"
	"strings"
)

// hexToColor converts a hex string to a color.RGBA
func hexToColor(hex string) color.RGBA {
	s := strings.TrimSpace(hex)
	if s == "" {
		return color.RGBA{}
	}

	// Remove leading '#'
	if s[0] == '#' {
		s = s[1:]
	}

	// Validate length
	switch len(s) {
	case 3: // #RGB → RRGGBB
		s = string([]byte{
			s[0], s[0],
			s[1], s[1],
			s[2], s[2],
		})
	case 4: // #RGBA → RRGGBBAA
		s = string([]byte{
			s[0], s[0],
			s[1], s[1],
			s[2], s[2],
			s[3], s[3],
		})
	case 6: // #RRGGBB
		// OK
	case 8: // #RRGGBBAA
		// OK
	default:
		return color.RGBA{}
	}

	// Parse as uint32
	n, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.RGBA{}
	}

	var r, g, b, a uint8
	switch len(s) {
	case 6:
		r = uint8(n >> 16)
		g = uint8((n >> 8) & 0xFF)
		b = uint8(n & 0xFF)
		a = 255 // opaque
	case 8:
		r = uint8(n >> 24)
		g = uint8((n >> 16) & 0xFF)
		b = uint8((n >> 8) & 0xFF)
		a = uint8(n & 0xFF)
	default:
		return color.RGBA{}
	}

	return color.RGBA{R: r, G: g, B: b, A: a}
}

// ToImage converts a 8x8 grid to an image.Image
func (g Grid) ToImage(size int) image.Image {
	if size <= 0 {
		size = 256
	}
	cellSize := size / 8
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, hexToColor(g.Bg))
		}
	}

	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			if g.G[i][j] {
				x0, y0 := j*cellSize, i*cellSize
				for dy := 0; dy < cellSize; dy++ {
					for dx := 0; dx < cellSize; dx++ {
						img.Set(x0+dx, y0+dy, hexToColor(g.Fg))
					}
				}
			}
		}
	}
	return img
}

// SavePNG saves a 8x8 grid to a PNG file
func (g *Grid) SavePNG(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, g.ToImage(0))
}

// ToPNGBase64 converts a 8x8 grid to a PNG base64 string
func (g *Grid) ToPNGBase64() string {
	buf := new(bytes.Buffer)
	_ = png.Encode(buf, g.ToImage(0))

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}
