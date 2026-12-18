package main

import "testing"

func TestDemoPeak(t *testing.T) {
	rep, err := Analyze(DemoLog())
	if err != nil {
		t.Fatal(err)
	}
	if rep.PeakMag != 13.2 || rep.PeakDay != 12 {
		t.Fatalf("peak %+v", rep)
	}
	if rep.RiseRate >= 0 {
		t.Fatalf("rise should brighten: %v", rep.RiseRate)
	}
	if rep.DeclineRate <= 0 {
		t.Fatalf("decline should fade: %v", rep.DeclineRate)
	}
}
func TestClassify(t *testing.T) {
	if Classify(0.08, false) != "fast-declining" {
		t.Fatal("fast")
	}
	if Classify(0.001, false) != "plateau" {
		t.Fatal("plateau")
	}
	if Classify(0.0, true) != "still-rising" {
		t.Fatal("rising")
	}
}
func TestNeedsTwoPoints(t *testing.T) {
	if _, err := Analyze(Log{Name: "x", Observations: []Observation{{0, 15, "V"}}}); err == nil {
		t.Fatal("expected error")
	}
}
func TestUnsortedInput(t *testing.T) {
	rep, err := Analyze(Log{Name: "x", Observations: []Observation{{10, 14, "V"}, {0, 18, "V"}, {5, 13, "V"}}})
	if err != nil {
		t.Fatal(err)
	}
	if rep.PeakDay != 5 || rep.LatestMag != 14 {
		t.Fatalf("%+v", rep)
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG(DemoLog()) != GraficoSVG(DemoLog()) {
		t.Fatal("not deterministic")
	}
}
