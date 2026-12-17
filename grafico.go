package main

import (
	"fmt"
	"sort"
	"strings"
)

// ChartSVG renders the tower schematic: one row per floor (top floor first),
// one cell per system colored by state. Deterministic byte-for-byte.
func ChartSVG(building string, readings []Reading) string {
	s, err := Analyze(building, readings)
	if err != nil {
		return "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 880 120\"></svg>\n"
	}
	floorSet := map[int]bool{}
	for _, r := range s.Reports {
		floorSet[r.Floor] = true
	}
	var floors []int
	for f := range floorSet {
		floors = append(floors, f)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(floors)))
	colors := map[string]string{"ok": "#b6f34c", "attention": "#facc15", "critical": "#ef4444"}
	labels := map[string]string{"water": "WATER kPa", "power": "POWER %", "elevator": "ELEVATOR s"}
	height := 150 + len(floors)*44 + 30
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 %d" role="img" aria-label="Building tower by floor and system">`+"\n", height))
	b.WriteString(fmt.Sprintf(`<rect width="880" height="%d" fill="#0a1006"/><text x="40" y="46" font-family="monospace" font-size="24" font-weight="700" fill="#f2fbe4">ARA 1080 — %s · health %.1f/100</text>`+"\n", height, s.Building, s.HealthScore))
	b.WriteString(fmt.Sprintf(`<text x="40" y="76" font-family="monospace" font-size="15" fill="#b9d68f">ok %d · attention %d · critical %d · %d floors</text>`+"\n", s.OK, s.Attention, s.Critical, s.Floors))
	for i, sys := range systemOrder {
		x := 170 + i*230
		b.WriteString(fmt.Sprintf(`<text x="%d" y="116" font-family="monospace" font-size="15" font-weight="700" fill="#b6f34c">%s</text>`+"\n", x, labels[sys]))
	}
	cell := map[string]CellReport{}
	for _, r := range s.Reports {
		cell[fmt.Sprintf("%d/%s", r.Floor, r.System)] = r
	}
	for i, f := range floors {
		y := 130 + i*44
		b.WriteString(fmt.Sprintf(`<text x="60" y="%d" font-family="monospace" font-size="17" font-weight="700" fill="#e6f5cf">%02d</text>`, y+26, f))
		for j, sys := range systemOrder {
			x := 170 + j*230
			r, ok := cell[fmt.Sprintf("%d/%s", f, sys)]
			if !ok {
				b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="200" height="36" rx="10" fill="#1a2410"/>`, x, y))
				continue
			}
			b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="200" height="36" rx="10" fill="%s" fill-opacity="0.88"/>`, x, y, colors[r.Status]))
			b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-family="monospace" font-size="16" font-weight="700" fill="#101a05">%g %s · %s</text>`, x+14, y+24, r.Value, r.Unit, r.Status))
		}
		b.WriteString("\n")
	}
	b.WriteString("</svg>\n")
	return b.String()
}
