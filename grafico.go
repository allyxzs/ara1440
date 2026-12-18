package main

import (
	"fmt"
	"strings"
)

// GraficoSVG draws the demo light curve (magnitude axis inverted: up = brighter).
func GraficoSVG(log Log) string {
	pts := log.Observations
	minDay, maxDay := pts[0].Day, pts[0].Day
	minMag, maxMag := pts[0].Mag, pts[0].Mag
	for _, p := range pts {
		if p.Day < minDay {
			minDay = p.Day
		}
		if p.Day > maxDay {
			maxDay = p.Day
		}
		if p.Mag < minMag {
			minMag = p.Mag
		}
		if p.Mag > maxMag {
			maxMag = p.Mag
		}
	}
	minMag -= 0.6
	maxMag += 0.6
	px := func(d float64) float64 { return 80 + (d-minDay)/(maxDay-minDay)*740 }
	py := func(m float64) float64 { return 80 + (m-minMag)/(maxMag-minMag)*320 }
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 480">`)
	b.WriteString(`<rect width="900" height="480" fill="#0b1020"/>`)
	b.WriteString(`<text x="80" y="48" fill="#fca5a5" font-size="26" font-family="monospace">Supernova Watch — light curve (mag, brighter up)</text>`)
	var line []string
	for _, p := range pts {
		line = append(line, fmt.Sprintf("%.1f,%.1f", px(p.Day), py(p.Mag)))
	}
	b.WriteString(fmt.Sprintf(`<polyline points="%s" fill="none" stroke="#fca5a5" stroke-width="4"/>`, strings.Join(line, " ")))
	for _, p := range pts {
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="6" fill="#fca5a5"/>`, px(p.Day), py(p.Mag)))
	}
	rep, _ := Analyze(log)
	b.WriteString(fmt.Sprintf(`<text x="80" y="448" fill="#94a3b8" font-size="16" font-family="monospace">peak %.1f mag at day %.0f · decline %.3f mag/day · %s</text>`,
		rep.PeakMag, rep.PeakDay, rep.DeclineRate, rep.Classification))
	b.WriteString("</svg>\n")
	return b.String()
}
