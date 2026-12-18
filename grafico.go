package main

import (
	"fmt"
	"strings"
)

func graficoSVG() string {
	res := demo()
	max := 0.0
	for _, r := range res.Rows {
		if r.RiskIndex > max {
			max = r.RiskIndex
		}
	}
	if max == 0 {
		max = 1
	}
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 760 420\">\n")
	b.WriteString("<rect width=\"760\" height=\"420\" fill=\"#0a1626\"/>\n")
	b.WriteString("<text x=\"30\" y=\"40\" font-family=\"sans-serif\" font-size=\"20\" fill=\"#eef6ff\">ARA 1420 — collision-risk index by shell</text>\n")
	for i, r := range res.Rows {
		y := 80 + i*80
		w := 430 * r.RiskIndex / max
		fmt.Fprintf(&b, "<text x=\"30\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#b9d2e8\">%s</text>\n", y+22, r.Name)
		fmt.Fprintf(&b, "<rect x=\"200\" y=\"%d\" width=\"%.1f\" height=\"30\" rx=\"8\" fill=\"#94a3b8\"/>\n", y, w)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#eef6ff\">%.1f (%s)</text>\n", 212+w, y+22, r.RiskIndex, r.Verdict)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
