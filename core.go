package main

import (
	"fmt"
	"math"
)

type Piece struct {
	Label     string  `json:"label"`
	DistanceM float64 `json:"distance_m"`
	TimeS     float64 `json:"time_s"`
	SPM       float64 `json:"spm"`
}
type Input struct {
	Pieces []Piece `json:"pieces"`
}
type Card struct {
	K string `json:"k"`
	V string `json:"v"`
}
type Row struct {
	Label string   `json:"label"`
	Cells []string `json:"cells"`
}
type Result struct {
	Cards    []Card   `json:"cards"`
	Rows     []Row    `json:"rows"`
	Warnings []string `json:"warnings"`
}

// Split500 is the pace per 500 m in seconds.
func Split500(distanceM, timeS float64) float64 { return timeS * 500 / distanceM }

// Watts uses the standard erg relation W = 2.80 * (500/split)^3.
func Watts(split float64) float64 { return 2.80 * math.Pow(500/split, 3) }

func fmtClock(s float64) string {
	m := int(s) / 60
	sec := s - float64(m*60)
	return fmt.Sprintf("%d:%04.1f", m, sec)
}

func Analyze(in Input) (Result, error) {
	if len(in.Pieces) == 0 {
		return Result{}, fmt.Errorf("pieces must not be empty")
	}
	var totDist, totTime, wSplit, wWatts float64
	rows := []Row{}
	warns := []string{}
	var firstSplit, lastSplit float64
	for i, p := range in.Pieces {
		if p.DistanceM <= 0 || p.TimeS <= 0 {
			return Result{}, fmt.Errorf("piece %d: distance_m and time_s must be positive", i)
		}
		if p.SPM < 0 || p.SPM > 60 {
			return Result{}, fmt.Errorf("piece %d: spm out of range", i)
		}
		split := Split500(p.DistanceM, p.TimeS)
		w := Watts(split)
		if i == 0 {
			firstSplit = split
		}
		lastSplit = split
		if p.SPM > 34 {
			warns = appendUnique(warns, "rate_high")
		}
		totDist += p.DistanceM
		totTime += p.TimeS
		wSplit += split * p.DistanceM
		wWatts += w * p.DistanceM
		label := p.Label
		if label == "" {
			label = fmt.Sprintf("Piece %d", i+1)
		}
		rows = append(rows, Row{Label: label, Cells: []string{
			fmtClock(split), fmt.Sprintf("%.0f W", w), fmt.Sprintf("%.0f spm", p.SPM)}})
	}
	if len(in.Pieces) > 1 && lastSplit-firstSplit > 10 {
		warns = appendUnique(warns, "split_fade")
	}
	return Result{
		Cards: []Card{
			{"total_distance", fmt.Sprintf("%.0f m", totDist)},
			{"total_time", fmtClock(totTime)},
			{"avg_split", fmtClock(wSplit / totDist)},
			{"avg_watts", fmt.Sprintf("%.0f W", wWatts/totDist)},
		},
		Rows: rows, Warnings: warns,
	}, nil
}

func appendUnique(s []string, v string) []string {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

func DemoInput() Input {
	return Input{Pieces: []Piece{
		{"Warm-up", 1000, 252, 20},
		{"Piece 1", 2000, 438, 28},
		{"Piece 2", 2000, 446, 29},
		{"Cool-down", 1000, 258, 19},
	}}
}

func DemoSeries() ([]string, []float64) {
	in := DemoInput()
	labels := []string{}
	values := []float64{}
	for _, p := range in.Pieces {
		labels = append(labels, p.Label)
		values = append(values, math.Round(Split500(p.DistanceM, p.TimeS)*10)/10)
	}
	return labels, values
}
