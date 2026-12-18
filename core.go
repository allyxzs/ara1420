package main

import (
	"fmt"
	"math"
	"sort"
)

const (
	earthRadiusKm = 6371.0
	muEarth       = 398600.4418 // km^3/s^2
)

type Shell struct {
	Name        string  `json:"name"`
	AltKm       float64 `json:"alt_km"`
	Count       float64 `json:"count"`
	ThicknessKm float64 `json:"thickness_km"`
}

type Row struct {
	Name        string  `json:"name"`
	AltKm       float64 `json:"alt_km"`
	PeriodMin   float64 `json:"period_min"`
	VelocityKms float64 `json:"velocity_kms"`
	Density     float64 `json:"density"`
	RiskIndex   float64 `json:"risk_index"`
	Lifetime    string  `json:"lifetime"`
	Mitigation  string  `json:"mitigation"`
	Verdict     string  `json:"verdict"`
	Hero        float64 `json:"hero"`
}

type Result struct {
	Rows    []Row              `json:"rows"`
	Summary map[string]float64 `json:"summary"`
}

func periodMin(altKm float64) float64 {
	r := earthRadiusKm + altKm
	return 2 * math.Pi * math.Sqrt(r*r*r/muEarth) / 60
}

func velocityKms(altKm float64) float64 {
	return math.Sqrt(muEarth / (earthRadiusKm + altKm))
}

// densityPerMillionKm3: tracked objects per 10^6 km^3 of shell volume.
func densityPerMillionKm3(s Shell) float64 {
	r := earthRadiusKm + s.AltKm
	volume := 4 * math.Pi * r * r * s.ThicknessKm
	return s.Count / volume * 1e6
}

// riskIndex is relative: density scaled by encounter velocity squared,
// normalised so a crowded LEO shell lands in the high band.
func riskIndex(s Shell) float64 {
	v := velocityKms(s.AltKm)
	return densityPerMillionKm3(s) * v * v * 12
}

func riskBand(index float64) string {
	switch {
	case index >= 60:
		return "severe"
	case index >= 25:
		return "high"
	case index >= 8:
		return "moderate"
	default:
		return "low"
	}
}

func lifetime(altKm float64) string {
	switch {
	case altKm < 400:
		return "months to a few years (strong drag)"
	case altKm < 700:
		return "years to decades"
	case altKm < 1200:
		return "centuries"
	case altKm < 30000:
		return "millennia"
	default:
		return "effectively permanent"
	}
}

func mitigation(altKm float64) string {
	switch {
	case altKm < 700:
		return "deorbit within 5 years of mission end; drag sails help"
	case altKm < 2000:
		return "active removal or graveyard orbit; passivate batteries and tanks"
	case altKm < 30000:
		return "raise to disposal orbit; avoid fragmentation events"
	default:
		return "re-orbit ~300 km above GEO belt at end of life"
	}
}

func round(v float64, places int) float64 {
	f := math.Pow(10, float64(places))
	return math.Round(v*f) / f
}

func mapShells(shells []Shell) (Result, error) {
	if len(shells) == 0 {
		return Result{}, fmt.Errorf("items must be a non-empty list")
	}
	rows := make([]Row, 0, len(shells))
	total, worst := 0.0, 0.0
	for _, s := range shells {
		if s.AltKm <= 0 || s.Count < 0 || s.ThicknessKm <= 0 {
			return Result{}, fmt.Errorf("alt_km and thickness_km must be positive, count >= 0")
		}
		name := s.Name
		if name == "" {
			name = "Unnamed shell"
		}
		idx := riskIndex(s)
		if idx > worst {
			worst = idx
		}
		total += s.Count
		rows = append(rows, Row{
			Name: name, AltKm: s.AltKm,
			PeriodMin: round(periodMin(s.AltKm), 1), VelocityKms: round(velocityKms(s.AltKm), 2),
			Density: round(densityPerMillionKm3(s), 2), RiskIndex: round(idx, 1),
			Lifetime: lifetime(s.AltKm), Mitigation: mitigation(s.AltKm),
			Verdict: riskBand(idx), Hero: s.Count,
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].AltKm < rows[j].AltKm })
	return Result{Rows: rows, Summary: map[string]float64{
		"count": float64(len(rows)), "total_objects": total, "worst_risk": round(worst, 1),
	}}, nil
}

func demoShells() []Shell {
	return []Shell{
		{Name: "LEO 550 km", AltKm: 550, Count: 4200, ThicknessKm: 100},
		{Name: "LEO 800 km", AltKm: 800, Count: 6100, ThicknessKm: 150},
		{Name: "MEO 20200 km", AltKm: 20200, Count: 900, ThicknessKm: 2000},
		{Name: "GEO 35786 km", AltKm: 35786, Count: 1100, ThicknessKm: 300},
	}
}

func demo() Result {
	r, _ := mapShells(demoShells())
	return r
}
