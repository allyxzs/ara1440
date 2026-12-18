package main

import (
	"fmt"
	"math"
	"sort"
)

// Observation is one photometric point: day since discovery, magnitude, band.
type Observation struct {
	Day  float64 `json:"day"`
	Mag  float64 `json:"mag"`
	Band string  `json:"band"`
}

type Log struct {
	Name         string        `json:"name"`
	Observations []Observation `json:"observations"`
}

type Report struct {
	Name           string  `json:"name"`
	Points         int     `json:"points"`
	PeakMag        float64 `json:"peak_mag"`
	PeakDay        float64 `json:"peak_day"`
	LatestMag      float64 `json:"latest_mag"`
	SpanDays       float64 `json:"span_days"`
	RiseRate       float64 `json:"rise_rate_mag_per_day"`    // negative = brightening
	DeclineRate    float64 `json:"decline_rate_mag_per_day"` // positive = fading
	Classification string  `json:"classification"`
	Brightening    bool    `json:"brightening"`
}

func slope(pts []Observation) float64 {
	if len(pts) < 2 {
		return 0
	}
	var sx, sy, sxx, sxy float64
	for _, p := range pts {
		sx += p.Day
		sy += p.Mag
		sxx += p.Day * p.Day
		sxy += p.Day * p.Mag
	}
	n := float64(len(pts))
	den := n*sxx - sx*sx
	if den == 0 {
		return 0
	}
	return (n*sxy - sx*sy) / den
}

// Classify is an honest shape heuristic, not a spectroscopic type.
func Classify(decline float64, stillRising bool) string {
	if stillRising {
		return "still-rising"
	}
	switch {
	case decline >= 0.05:
		return "fast-declining"
	case decline >= 0.015:
		return "moderate-decline"
	case decline > -0.005:
		return "plateau"
	default:
		return "rebrightening"
	}
}

func Analyze(log Log) (Report, error) {
	if len(log.Observations) < 2 {
		return Report{}, fmt.Errorf("need at least 2 observations")
	}
	pts := append([]Observation(nil), log.Observations...)
	sort.Slice(pts, func(i, j int) bool { return pts[i].Day < pts[j].Day })
	peak := pts[0]
	for _, p := range pts {
		if p.Mag < peak.Mag {
			peak = p
		}
	}
	var before, after []Observation
	for _, p := range pts {
		if p.Day <= peak.Day {
			before = append(before, p)
		}
		if p.Day >= peak.Day {
			after = append(after, p)
		}
	}
	decline := slope(after)
	stillRising := peak.Day == pts[len(pts)-1].Day
	round := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	return Report{
		Name:           log.Name,
		Points:         len(pts),
		PeakMag:        peak.Mag,
		PeakDay:        peak.Day,
		LatestMag:      pts[len(pts)-1].Mag,
		SpanDays:       round(pts[len(pts)-1].Day - pts[0].Day),
		RiseRate:       round(slope(before)),
		DeclineRate:    round(decline),
		Classification: Classify(decline, stillRising),
		Brightening:    pts[len(pts)-1].Mag < pts[len(pts)-2].Mag,
	}, nil
}

// DemoLog is fictional and fixed: SN 2026demo, reference date 2026-12-18.
func DemoLog() Log {
	return Log{Name: "SN 2026demo (fictional)", Observations: []Observation{
		{0, 18.9, "V"}, {2, 17.4, "V"}, {4, 15.8, "V"}, {6, 14.6, "V"},
		{8, 13.9, "V"}, {10, 13.5, "V"}, {12, 13.2, "V"}, {14, 13.3, "V"},
		{18, 13.7, "V"}, {24, 14.3, "V"}, {32, 15.1, "V"}, {44, 16.2, "V"},
		{60, 17.6, "V"},
	}}
}
