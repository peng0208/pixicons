package pixicons

import (
	"encoding/base64"
	"fmt"
	"os"
)

// ToSVG converts a 8x8 grid to an SVG string
func (g *Grid) ToSVG() string {
	const svgHeader = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8 8" shape-rendering="crispEdges">`
	const svgFooter = `</svg>`

	var rects []string
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			if g.G[i][j] {
				rects = append(rects, fmt.Sprintf(
					`<rect x="%d" y="%d" width="1" height="1" fill="%s"/>`,
					j, i, g.Fg,
				))
			}
		}
	}
	return svgHeader + "\n" + `<rect width="8" height="8" fill="#fff"/>` + "\n" + fmt.Sprint(rects) + svgFooter
}

// SaveSVG writes a 8x8 grid to a SVG file
func (g *Grid) SaveSVG(path string) error {
	return os.WriteFile(path, []byte(g.ToSVG()), 0644)
}

// ToSVGBase64 converts a 8x8 grid to an SVG base64 string
func (g *Grid) ToSVGBase64() string {
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte(g.ToSVG()))

}
