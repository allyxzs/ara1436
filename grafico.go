package main

import (
	"fmt"
	"math"
	"strings"
)

func GraficoSVG() string {
	objs := DemoObjects()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="980" height="380" viewBox="0 0 980 380"><rect width="980" height="380" fill="#070b16"/>`)
	b.WriteString(`<text x="30" y="44" fill="#fff" font-size="24" font-weight="bold">ARA 1436 · Schwarzschild radius (log scale)</text>`)
	for i, o := range objs {
		y := 90 + i*82
		w := int(90 * math.Log10(o.SchwarzschildKm+1))
		if w > 560 {
			w = 560
		}
		fmt.Fprintf(&b, `<text x="30" y="%d" fill="#fed7aa" font-size="17">%s</text>`, y+26, o.Name)
		fmt.Fprintf(&b, `<rect x="270" y="%d" width="%d" height="38" rx="12" fill="#f97316"/>`, y, w)
		fmt.Fprintf(&b, `<text x="%d" y="%d" fill="#fff" font-size="16">%.4g km</text>`, 282+w, y+26, o.SchwarzschildKm)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
