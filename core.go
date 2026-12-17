package main

import (
	"fmt"
	"math"
	"sort"
)

// Systems monitored per floor. Metric per system:
//
//	water    -> water pressure in kPa
//	power    -> electrical load as % of circuit capacity
//	elevator -> elevator wait time in seconds
var systemOrder = []string{"water", "power", "elevator"}

var systemUnit = map[string]string{"water": "kPa", "power": "%", "elevator": "s"}

type Reading struct {
	Floor  int     `json:"floor"`
	System string  `json:"system"`
	Value  float64 `json:"value"`
}

type CellReport struct {
	Floor    int     `json:"floor"`
	System   string  `json:"system"`
	Value    float64 `json:"value"`
	Unit     string  `json:"unit"`
	Status   string  `json:"status"` // ok|attention|critical
	Severity int     `json:"severity"`
}

type SystemSummary struct {
	System     string  `json:"system"`
	Unit       string  `json:"unit"`
	Count      int     `json:"count"`
	OK         int     `json:"ok"`
	Attention  int     `json:"attention"`
	Critical   int     `json:"critical"`
	AvgValue   float64 `json:"avg_value"`
	WorstState string  `json:"worst_status"`
}

type Summary struct {
	Agent       string          `json:"agent"`
	Date        string          `json:"date"`
	Building    string          `json:"building"`
	Count       int             `json:"count"`
	Floors      int             `json:"floors"`
	HealthScore float64         `json:"health_score"`
	OK          int             `json:"ok"`
	Attention   int             `json:"attention"`
	Critical    int             `json:"critical"`
	Systems     []SystemSummary `json:"systems"`
	Alerts      []CellReport    `json:"alerts"`
	Reports     []CellReport    `json:"reports"`
}

// Classify applies the thresholds of each system:
//
//	water kPa:    critical <100 or >500; attention <150 or >450
//	power %:      critical >=90;         attention >=75
//	elevator s:   critical >=120;        attention >=60
func Classify(system string, value float64) (string, int, error) {
	switch system {
	case "water":
		if value < 100 || value > 500 {
			return "critical", 2, nil
		}
		if value < 150 || value > 450 {
			return "attention", 1, nil
		}
	case "power":
		if value >= 90 {
			return "critical", 2, nil
		}
		if value >= 75 {
			return "attention", 1, nil
		}
	case "elevator":
		if value >= 120 {
			return "critical", 2, nil
		}
		if value >= 60 {
			return "attention", 1, nil
		}
	default:
		return "", 0, fmt.Errorf("unknown system %q (water|power|elevator)", system)
	}
	return "ok", 0, nil
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func systemIndex(s string) int {
	for i, v := range systemOrder {
		if v == s {
			return i
		}
	}
	return len(systemOrder)
}

// Analyze classifies every floor/system reading, computes the building
// health score 100*(ok + 0.5*attention)/total and a per-system summary.
func Analyze(building string, readings []Reading) (Summary, error) {
	if len(readings) == 0 {
		return Summary{}, fmt.Errorf("no readings")
	}
	if building == "" {
		building = "Unnamed building"
	}
	s := Summary{Agent: "ara1080", Date: "2026-12-17", Building: building,
		Count: len(readings), Alerts: []CellReport{}}
	seen := map[string]bool{}
	floors := map[int]bool{}
	perSystem := map[string]*SystemSummary{}
	sums := map[string]float64{}
	for _, sys := range systemOrder {
		perSystem[sys] = &SystemSummary{System: sys, Unit: systemUnit[sys], WorstState: "ok"}
	}
	for _, r := range readings {
		if r.Floor < 0 || r.Floor > 200 {
			return Summary{}, fmt.Errorf("floor out of range: %d", r.Floor)
		}
		if r.Value < 0 {
			return Summary{}, fmt.Errorf("negative value on floor %d %s", r.Floor, r.System)
		}
		key := fmt.Sprintf("%d/%s", r.Floor, r.System)
		if seen[key] {
			return Summary{}, fmt.Errorf("duplicate reading for floor %d %s", r.Floor, r.System)
		}
		seen[key] = true
		status, sev, err := Classify(r.System, r.Value)
		if err != nil {
			return Summary{}, err
		}
		rep := CellReport{Floor: r.Floor, System: r.System, Value: r.Value,
			Unit: systemUnit[r.System], Status: status, Severity: sev}
		s.Reports = append(s.Reports, rep)
		floors[r.Floor] = true
		ss := perSystem[r.System]
		ss.Count++
		sums[r.System] += r.Value
		switch status {
		case "ok":
			s.OK++
			ss.OK++
		case "attention":
			s.Attention++
			ss.Attention++
			s.Alerts = append(s.Alerts, rep)
		case "critical":
			s.Critical++
			ss.Critical++
			s.Alerts = append(s.Alerts, rep)
		}
		if sev == 2 {
			ss.WorstState = "critical"
		} else if sev == 1 && ss.WorstState == "ok" {
			ss.WorstState = "attention"
		}
	}
	s.Floors = len(floors)
	s.HealthScore = round1(100 * (float64(s.OK) + 0.5*float64(s.Attention)) / float64(s.Count))
	for _, sys := range systemOrder {
		ss := perSystem[sys]
		if ss.Count > 0 {
			ss.AvgValue = round1(sums[sys] / float64(ss.Count))
			s.Systems = append(s.Systems, *ss)
		}
	}
	sort.SliceStable(s.Alerts, func(i, j int) bool {
		if s.Alerts[i].Severity != s.Alerts[j].Severity {
			return s.Alerts[i].Severity > s.Alerts[j].Severity
		}
		if s.Alerts[i].Floor != s.Alerts[j].Floor {
			return s.Alerts[i].Floor > s.Alerts[j].Floor
		}
		return systemIndex(s.Alerts[i].System) < systemIndex(s.Alerts[j].System)
	})
	sort.SliceStable(s.Reports, func(i, j int) bool {
		if s.Reports[i].Floor != s.Reports[j].Floor {
			return s.Reports[i].Floor > s.Reports[j].Floor
		}
		return systemIndex(s.Reports[i].System) < systemIndex(s.Reports[j].System)
	})
	return s, nil
}

// DemoReadings is a fixed, fictional 12-floor tower (offline, deterministic).
func DemoReadings() []Reading {
	overrides := map[string]float64{
		"9/water": 92, "7/power": 93, "4/elevator": 135, // critical
		"11/water": 138, "12/power": 78, "5/power": 81, "2/elevator": 74, // attention
	}
	var rs []Reading
	for floor := 1; floor <= 12; floor++ {
		base := map[string]float64{
			"water":    float64(260 + (floor%5)*18),
			"power":    float64(42 + (floor*7)%28),
			"elevator": float64(18 + (floor*5)%32),
		}
		for _, sys := range systemOrder {
			v := base[sys]
			if ov, ok := overrides[fmt.Sprintf("%d/%s", floor, sys)]; ok {
				v = ov
			}
			rs = append(rs, Reading{Floor: floor, System: sys, Value: v})
		}
	}
	return rs
}

const DemoBuilding = "Aurora Tower"
