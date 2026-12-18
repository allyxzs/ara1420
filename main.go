package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const port = 14200

func printResult(res Result, lang string) {
	labels := map[string][4]string{
		"en": {"Space Debris Mapper", "shells", "tracked objects", "highest risk index"},
		"pt": {"Space Debris Mapper", "cascas", "objetos rastreados", "maior índice de risco"},
		"es": {"Space Debris Mapper", "capas", "objetos rastreados", "mayor índice de riesgo"},
	}
	l, ok := labels[lang]
	if !ok {
		l = labels["en"]
	}
	fmt.Printf("ARA 1420 — %s (demo, 2026-12-18)\n", l[0])
	for _, r := range res.Rows {
		fmt.Printf("- %-14s %7.0f km  period %7.1f min  %5.2f km/s  density %6.2f  risk %-8s %s\n",
			r.Name, r.AltKm, r.PeriodMin, r.VelocityKms, r.Density, r.Verdict, r.Lifetime)
	}
	fmt.Printf("%.0f %s · %.0f %s · %s %.1f\n", res.Summary["count"], l[1],
		res.Summary["total_objects"], l[2], l[3], res.Summary["worst_risk"])
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pageHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1420", "porta": port})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, demo())
	})
	mux.HandleFunc("/api/map", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var body struct {
			Items []Shell `json:"items"`
			Shell
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		shells := body.Items
		if len(shells) == 0 {
			shells = []Shell{body.Shell}
		}
		res, err := mapShells(shells)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			filtered = append(filtered, args[i])
		}
	}
	args = filtered
	cmd := "--help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1420 1.0.0")
	case "demo":
		printResult(demo(), lang)
	case "map":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1420 map <file.json>")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var body struct {
			Items []Shell `json:"items"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := mapShells(body.Items)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(res, lang)
	case "grafico":
		svg := graficoSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		fmt.Printf("ARA 1420 Space Debris Mapper at http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("usage: ara1420 demo|map <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
	}
}
