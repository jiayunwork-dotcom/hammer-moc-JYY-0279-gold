package moc

import (
	"math"
	"testing"
)

func TestSummarize(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	s := Summarize(res)
	if s.PeakHead <= 0 || s.Joukowski <= 0 {
		t.Fatalf("summary invalid: %+v", s)
	}
	if !s.PassedInstantClose(0.10) {
		t.Fatalf("instant close should pass 10%%: tol=%.4f", s.JoukowskiTolerance())
	}
}

func TestPeriodAgrees(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	s := Summarize(res)
	if !s.PeriodAgrees(0.30) {
		t.Fatalf("second peak %.3f should be near period %.3f", s.SecondPeak, s.Period)
	}
}

func TestDescribe(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	d := Describe(res)
	if !contains(d, "Joukowski") {
		t.Fatalf("describe missing key info: %q", d)
	}
}

func TestResultCompatible(t *testing.T) {
	cfg := instantConfig()
	res, _ := cfg.Run()
	if !ResultCompatible(res, cfg) {
		t.Fatal("result should be compatible with its config")
	}
}

func TestCheckStepLimitHit(t *testing.T) {
	if !CheckStepLimitHit(100, 100) {
		t.Fatal("at limit should report hit")
	}
	if CheckStepLimitHit(50, 100) {
		t.Fatal("below limit should not report hit")
	}
}

func TestEstimatedPeriod(t *testing.T) {
	if math.Abs(EstimatedPeriod(1000, 1000)-4) > 1e-12 {
		t.Fatal("estimated period wrong")
	}
}

func TestSlowCloseSummary(t *testing.T) {
	cfg := instantConfig()
	slow := cfg
	slow.Valve.InitialOpening = cfg.Valve.InitialOpening
	slow.Valve.CloseTime = 6.0
	res, err := slow.Run()
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	s := Summarize(res)
	instant := Summarize(mustRun(cfg))
	if s.PeakHead >= instant.PeakHead {
		t.Fatalf("slow peak %.3f should be below instant %.3f", s.PeakHead, instant.PeakHead)
	}
}

func mustRun(cfg SimConfig) SimResult {
	res, err := cfg.Run()
	if err != nil {
		panic(err)
	}
	return res
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
