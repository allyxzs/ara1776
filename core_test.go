package main

import (
	"math"
	"testing"
)

func TestSplitAndWatts(t *testing.T) {
	if got := Split500(2000, 440); got != 110 {
		t.Fatalf("split = %v, want 110", got)
	}
	// 2:00 split -> 2.80 * (500/120)^3 = 202.5 W (known erg value)
	if got := Watts(120); math.Abs(got-202.5) > 0.6 {
		t.Fatalf("watts(120) = %v, want ~202.5", got)
	}
}
func TestDemoAnalyze(t *testing.T) {
	r, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Rows) != 4 || len(r.Cards) != 4 {
		t.Fatalf("rows/cards = %d/%d", len(r.Rows), len(r.Cards))
	}
	if r.Cards[0].V != "6000 m" {
		t.Fatalf("total distance = %s", r.Cards[0].V)
	}
}
func TestWarnings(t *testing.T) {
	r, _ := Analyze(Input{Pieces: []Piece{{"A", 500, 100, 36}, {"B", 500, 130, 20}}})
	found := map[string]bool{}
	for _, w := range r.Warnings {
		found[w] = true
	}
	if !found["rate_high"] || !found["split_fade"] {
		t.Fatalf("warnings = %v", r.Warnings)
	}
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil {
		t.Fatal("empty pieces must error")
	}
	if _, err := Analyze(Input{Pieces: []Piece{{"A", 0, 100, 20}}}); err == nil {
		t.Fatal("zero distance must error")
	}
}
func TestClock(t *testing.T) {
	if fmtClock(125.5) != "2:05.5" {
		t.Fatalf("clock = %s", fmtClock(125.5))
	}
}
