package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func head(lang string) string {
	switch lang {
	case "pt":
		return "Vigia de Supernovas — demo (2026-12-18)"
	case "es":
		return "Vigilancia de Supernovas — demo (2026-12-18)"
	default:
		return "Supernova Watch — demo (2026-12-18)"
	}
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	if lang != "en" && lang != "pt" && lang != "es" {
		fmt.Fprintln(os.Stderr, "lang must be en|pt|es")
		os.Exit(2)
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1440", version)
	case "demo":
		log := DemoLog()
		rep, _ := Analyze(log)
		fmt.Println(head(lang))
		fmt.Printf("  %s: %d points over %.0f days\n", rep.Name, rep.Points, rep.SpanDays)
		fmt.Printf("  peak %.1f mag at day %.0f · rise %.3f mag/day · decline %.3f mag/day\n",
			rep.PeakMag, rep.PeakDay, rep.RiseRate, rep.DeclineRate)
		fmt.Printf("  shape: %s · latest %.1f mag\n", rep.Classification, rep.LatestMag)
	case "log":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: log <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var log Log
		if err := json.Unmarshal(data, &log); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		rep, err := Analyze(log)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		out, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(out))
	case "grafico":
		svg := GraficoSVG(DemoLog())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: demo | log <file.json> | grafico [path] | serve | --version")
		os.Exit(2)
	}
}
