package main

import (
	"os"
	"strings"
	"testing"
)

func TestClassifyThresholds(t *testing.T) {
	cases := []struct {
		sys string
		v   float64
		s   string
	}{
		{"water", 280, "ok"}, {"water", 150, "ok"}, {"water", 149, "attention"},
		{"water", 99, "critical"}, {"water", 451, "attention"}, {"water", 501, "critical"},
		{"power", 74, "ok"}, {"power", 75, "attention"}, {"power", 90, "critical"},
		{"elevator", 59, "ok"}, {"elevator", 60, "attention"}, {"elevator", 120, "critical"},
	}
	for _, c := range cases {
		if s, _, err := Classify(c.sys, c.v); err != nil || s != c.s {
			t.Errorf("%s %v: %s %v != %s", c.sys, c.v, s, err, c.s)
		}
	}
	if _, _, err := Classify("gas", 1); err == nil {
		t.Fatal("unknown system should fail")
	}
}
func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoBuilding, DemoReadings())
	if err != nil || s.Count != 36 || s.Floors != 12 || s.OK != 29 || s.Attention != 4 || s.Critical != 3 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.HealthScore != 86.1 {
		t.Fatalf("health %v != 86.1", s.HealthScore)
	}
	if len(s.Alerts) != 7 || s.Alerts[0].Severity != 2 || len(s.Systems) != 3 {
		t.Fatalf("alerts/systems %+v", s)
	}
	for _, ss := range s.Systems {
		if ss.Count != 12 {
			t.Fatalf("system %s count %d", ss.System, ss.Count)
		}
	}
	// reports sorted top floor first, water/power/elevator order
	if s.Reports[0].Floor != 12 || s.Reports[0].System != "water" || s.Reports[2].System != "elevator" {
		t.Fatalf("report order %+v", s.Reports[:3])
	}
}
func TestAnalyzeErrors(t *testing.T) {
	if _, err := Analyze("x", nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze("x", []Reading{{1, "water", -1}}); err == nil {
		t.Fatal("negative should fail")
	}
	if _, err := Analyze("x", []Reading{{1, "gas", 1}}); err == nil {
		t.Fatal("unknown system should fail")
	}
	if _, err := Analyze("x", []Reading{{1, "water", 200}, {1, "water", 210}}); err == nil {
		t.Fatal("duplicate should fail")
	}
	if _, err := Analyze("x", []Reading{{-1, "water", 200}}); err == nil {
		t.Fatal("floor should fail")
	}
}
func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoBuilding, DemoReadings()), ChartSVG(DemoBuilding, DemoReadings())
	if a != b || !strings.Contains(a, "Aurora Tower") || !strings.Contains(a, "#b6f34c") {
		t.Fatal("chart")
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1080-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "#b6f34c"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "tower", "floor", "water", "power", "elevator", "ok", "attention", "critical", "thresholds", "indicators", "healthlabel", "floors", "readings", "alerts", "systems", "alertpanel", "try", "tryhint", "analyze", "limits", "avg", "noalerts", "updated", "err"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "10800"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
