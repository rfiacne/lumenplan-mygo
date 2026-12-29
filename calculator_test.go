package main

import (
	"math"
	"testing"
)

func TestCalculateKnownLumens(t *testing.T) {
	svc := CalculatorService{}
	res := svc.Calculate(CalcRequest{
		Mode:            "lumens",
		AreaMode:        "dims",
		TargetLux:       300,
		Length:          6,
		Width:           6,
		UF:              0.8,
		MF:              0.8,
		FixtureLumens:   2500,
		AssumedEfficacy: 120,
		HoursPerDay:     6,
		ElecRate:        0.18,
	})

	if math.Abs(res.TotalLumens-16875) > 0.01 {
		t.Fatalf("expected total lumens 16875, got %.2f", res.TotalLumens)
	}
	if res.Count != 7 {
		t.Fatalf("expected fixture count 7, got %d", res.Count)
	}
	if math.Abs(res.ExactCount-6.75) > 0.01 {
		t.Fatalf("expected exact count 6.75, got %.2f", res.ExactCount)
	}
}

func TestCalculateKnownWatts(t *testing.T) {
	svc := CalculatorService{}
	res := svc.Calculate(CalcRequest{
		Mode:         "watts",
		AreaMode:     "direct",
		TargetLux:    300,
		Area:         36,
		UF:           0.8,
		MF:           0.8,
		Efficacy:     120,
		FixtureWatts: 40,
		HoursPerDay:  6,
		ElecRate:     0.18,
	})

	if math.Abs(res.PerFixtureLm-4800) > 0.01 {
		t.Fatalf("expected per-fixture lumens 4800, got %.2f", res.PerFixtureLm)
	}
	if math.Abs(res.ExactCount-3.515625) > 0.001 {
		t.Fatalf("expected exact count ~3.52, got %.4f", res.ExactCount)
	}
	if res.Count != 4 {
		t.Fatalf("expected recommended rounded-up count 4, got %d", res.Count)
	}
}

func TestCalculateMixedFixtures(t *testing.T) {
	svc := CalculatorService{}
	res := svc.Calculate(CalcRequest{
		Mode:      "mixed",
		AreaMode:  "dims",
		TargetLux: 300,
		Length:    6,
		Width:     6,
		UF:        0.8,
		MF:        0.8,
		MixedFixtures: []FixtureGroup{
			{ID: "m1", Name: "主灯", Watts: 40, Efficacy: 120, Qty: 1}, // 4800 lm, 40 W
			{ID: "m2", Name: "筒灯", Watts: 10, Efficacy: 100, Qty: 6}, // 6000 lm, 60 W
			{ID: "m3", Name: "灯带", Watts: 18, Efficacy: 90, Qty: 1},  // 1620 lm, 18 W
		},
		HoursPerDay: 6,
		ElecRate:    0.18,
	})

	if res.Count != 8 {
		t.Fatalf("expected total fixture count 8, got %d", res.Count)
	}
	if math.Abs(res.ProvidedLumens-12420) > 0.01 {
		t.Fatalf("expected provided lumens 12420, got %.2f", res.ProvidedLumens)
	}
	if math.Abs(res.TotalPower-118) > 0.01 {
		t.Fatalf("expected total power 118 W, got %.2f", res.TotalPower)
	}
	if math.Abs(res.LumenGap-4455) > 0.01 {
		t.Fatalf("expected lumen gap 4455, got %.2f", res.LumenGap)
	}
}
