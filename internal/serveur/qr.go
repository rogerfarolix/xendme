package serveur

import (
	"fmt"
	"strings"

	"rsc.io/qr"
)

// QRSVG dessine le QR code de texte en SVG net à toutes les tailles.
func QRSVG(texte string) (string, error) {
	c, err := qr.Encode(texte, qr.M)
	if err != nil {
		return "", err
	}
	const marge = 4
	n := c.Size + 2*marge
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, n, n)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="`, n, n)
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; x++ {
			if c.Black(x, y) {
				fmt.Fprintf(&b, "M%d %dh1v1h-1z", x+marge, y+marge)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String(), nil
}
