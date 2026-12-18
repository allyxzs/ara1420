package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestKeplerKnownValues(t *testing.T) {
	if p := periodMin(35786); math.Abs(p-1436) > 3 {
		t.Fatalf("GEO period = %.1f min, want ~1436", p)
	}
	if v := velocityKms(550); math.Abs(v-7.59) > 0.05 {
		t.Fatalf("LEO 550 velocity = %.2f km/s, want ~7.59", v)
	}
	if periodMin(800) <= periodMin(400) {
		t.Fatal("higher shell must have longer period")
	}
}

func TestDensityAndRisk(t *testing.T) {
	crowded := Shell{Name: "LEO", AltKm: 800, Count: 6100, ThicknessKm: 150}
	sparse := Shell{Name: "MEO", AltKm: 20200, Count: 900, ThicknessKm: 2000}
	if densityPerMillionKm3(crowded) <= densityPerMillionKm3(sparse) {
		t.Fatal("crowded LEO shell should be denser")
	}
	if riskBand(riskIndex(crowded)) == "low" {
		t.Fatal("crowded LEO shell should not be low risk")
	}
	if riskBand(0) != "low" || riskBand(100) != "severe" {
		t.Fatal("risk band edges wrong")
	}
}

func TestLifetimeBands(t *testing.T) {
	if !strings.Contains(lifetime(350), "drag") {
		t.Fatal("low shell should decay by drag")
	}
	if lifetime(35786) != "effectively permanent" {
		t.Fatal("GEO debris is effectively permanent")
	}
}

func TestDemoSortedAndSummary(t *testing.T) {
	res := demo()
	if len(res.Rows) != 4 || res.Summary["count"] != 4 {
		t.Fatal("demo should map 4 shells")
	}
	for i := 1; i < len(res.Rows); i++ {
		if res.Rows[i].AltKm < res.Rows[i-1].AltKm {
			t.Fatal("rows must sort by altitude")
		}
	}
	if _, err := mapShells(nil); err == nil {
		t.Fatal("empty input must error")
	}
	if _, err := mapShells([]Shell{{AltKm: -1, ThicknessKm: 10}}); err == nil {
		t.Fatal("negative altitude must error")
	}
}

func TestHealthAndMapEndpoints(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["agente"] != "ara1420" || health["porta"].(float64) != 14200 {
		t.Fatalf("bad health: %v", health)
	}
	body := strings.NewReader(`{"name":"LEO","alt_km":550,"count":100,"thickness_km":100}`)
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/map", body))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/map = %d", rec.Code)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "ARA 1420") {
		t.Fatal("grafico must be deterministic and labelled")
	}
}

func TestTrilingualPage(t *testing.T) {
	re := regexp.MustCompile(`(?s)var I18N=(\{.*?\});\nvar FIELDS`)
	m := re.FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("I18N dictionary not found in page")
	}
	var i18n map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &i18n); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"pt", "es"} {
		if len(i18n[lang]) != len(i18n["en"]) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(i18n[lang]), len(i18n["en"]))
		}
		for k := range i18n["en"] {
			if _, ok := i18n[lang][k]; !ok {
				t.Fatalf("%s missing key %s", lang, k)
			}
		}
	}
	if !strings.Contains(pageHTML, `data-lang="pt"`) || !strings.Contains(pageHTML, "localStorage") {
		t.Fatal("page needs language selector with saved preference")
	}
}

func TestReadmesLinked(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Fatalf("%s missing %s", name, link)
			}
		}
	}
}
