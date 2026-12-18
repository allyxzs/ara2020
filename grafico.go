package main

import (
	"fmt"
	"strings"
)

func Grafico() string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="640" height="360" viewBox="0 0 640 360">`)
	b.WriteString(`<rect width="640" height="360" fill="#0a1424"/><text x="30" y="40" fill="#ffffff" font-size="22" font-family="sans-serif">ARA 2020 · Construction Robot Planner</text>`)
	for i, r := range Demo().Items {
		y := 70 + i*52
		name := r.Name
		if len(name) > 38 { name = name[:38] }
		fmt.Fprintf(&b, `<text x="30" y="%d" fill="#dbe7f5" font-size="15" font-family="sans-serif">%s</text><rect x="30" y="%d" width="520" height="14" rx="7" fill="#16263f"/><rect x="30" y="%d" width="%d" height="14" rx="7" fill="#34d399"/><text x="560" y="%d" fill="#fbbf24" font-size="16" font-family="sans-serif">%.1f</text>`,
			y+18, name, y+24, y+24, int(r.Score*5.2), y+37, r.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
