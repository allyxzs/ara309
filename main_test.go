package main

import (
	"math"
	"testing"
)

func pts(values ...float64) []Point {
	out := make([]Point, len(values))
	for i, v := range values {
		out[i] = Point{Value: v}
	}
	return out
}

func TestAnalyzeLinearTrend(t *testing.T) {
	r, err := analyze(pts(1, 2, 3, 4), 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Slope != 1 || r.Intercept != 1 || r.Mean != 2.5 || r.R2 != 1 {
		t.Fatalf("unexpected result: %+v", r)
	}
	if len(r.Forecast) != 2 || r.Forecast[0] != 5 || r.Forecast[1] != 6 {
		t.Fatalf("unexpected forecast: %v", r.Forecast)
	}
	if r.MovingAverage[3] != 3.5 {
		t.Fatalf("moving average = %v, want 3.5", r.MovingAverage[3])
	}
}

func TestAnalyzeConstantSeries(t *testing.T) {
	r, err := analyze(pts(7, 7, 7), 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if r.Slope != 0 || r.R2 != 1 || r.ResidualStdDev != 0 || r.Forecast[0] != 7 {
		t.Fatalf("unexpected result: %+v", r)
	}
}

func TestAnalyzeRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		points          []Point
		periods, window int
	}{
		{pts(1), 1, 1},                 // fewer than two points
		{pts(1, 2), -1, 1},             // negative periods
		{pts(1, 2), 61, 1},             // periods above limit
		{pts(1, 2), 1, 0},              // window below 1
		{pts(1, 2), 1, 3},              // window above count
		{pts(1, math.NaN()), 1, 1},     // NaN value
		{pts(1, math.Inf(1)), 1, 1},    // infinite value
	}
	for i, c := range cases {
		if _, err := analyze(c.points, c.periods, c.window); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}
