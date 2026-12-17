package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type cliText struct {
	title, health, floors, readings, alerts, systems, floor string
	status, system                                          map[string]string
}

var cliTexts = map[string]cliText{
	"en": {"ARA 1080 — Building Monitor (demo, 2026-12-17)", "health", "floors", "readings", "alerts", "systems", "floor",
		map[string]string{"ok": "ok", "attention": "attention", "critical": "critical"},
		map[string]string{"water": "water", "power": "power", "elevator": "elevator"}},
	"pt": {"ARA 1080 — Monitor de Prédios (demo, 2026-12-17)", "saúde", "andares", "leituras", "alertas", "sistemas", "andar",
		map[string]string{"ok": "ok", "attention": "atenção", "critical": "crítico"},
		map[string]string{"water": "água", "power": "energia", "elevator": "elevador"}},
	"es": {"ARA 1080 — Monitor de Edificios (demo, 2026-12-17)", "salud", "plantas", "lecturas", "alertas", "sistemas", "planta",
		map[string]string{"ok": "ok", "attention": "atención", "critical": "crítico"},
		map[string]string{"water": "agua", "power": "energía", "elevator": "ascensor"}},
}

func printSummary(s Summary, lang string, demo bool) {
	t := cliTexts[lang]
	title := t.title
	if !demo {
		title = strings.Replace(title, " (demo, ", " (", 1)
	}
	fmt.Printf("%s · %s\n", title, s.Building)
	fmt.Printf("%s %.1f/100 · %d %s · %d %s · ok %d · %s %d · %s %d\n",
		t.health, s.HealthScore, s.Floors, t.floors, s.Count, t.readings,
		s.OK, t.status["attention"], s.Attention, t.status["critical"], s.Critical)
	fmt.Printf("%s:\n", t.alerts)
	for _, a := range s.Alerts {
		fmt.Printf("- %s %-3d %-9s %6g %-3s %s\n", t.floor, a.Floor, t.system[a.System], a.Value, a.Unit, t.status[a.Status])
	}
	fmt.Printf("%s:\n", t.systems)
	for _, ss := range s.Systems {
		fmt.Printf("- %-9s avg %7.1f %-3s ok %d · %s %d · %s %d\n",
			t.system[ss.System], ss.AvgValue, ss.Unit, ss.OK, t.status["attention"], ss.Attention, t.status["critical"], ss.Critical)
	}
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1080 1.0.0")
	case "demo":
		s, err := Analyze(DemoBuilding, DemoReadings())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang, true)
	case "monitor", "analyze", "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1080 monitor exemplo/leituras.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req monitorRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Building, req.Readings)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang, false)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoBuilding, DemoReadings())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | monitor <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
