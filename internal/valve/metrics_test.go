package valve

import (
	"math"
	"testing"
)

func TestMetricsMonotonic(t *testing.T) {
	v, _ := New(4.0)
	m := v.Metrics()
	if !m.Monotonic() {
		t.Fatalf("metrics not monotonic: %+v", m)
	}
	if m.OpenAtQuarter <= m.OpenAtThreeQ {
		t.Fatal("opening should decrease over time")
	}
}

func TestHalfByMidpoint(t *testing.T) {
	v, _ := New(4.0)
	m := v.Metrics()
	if !m.HalfByMidpoint() {
		t.Fatalf("linear close should be at half by midpoint: %+v", m)
	}
}

func TestSmoothness(t *testing.T) {
	v, _ := New(4.0)
	s := v.Smoothness(1.0)
	if s >= 0 {
		t.Fatalf("closing derivative should be negative, got %v", s)
	}
}

func TestIntegralOfSquare(t *testing.T) {
	v, _ := New(4.0)
	iv := v.IntegralOfSquare(4.0)
	if iv <= 0 {
		t.Fatalf("integral should be positive: %v", iv)
	}
}

func TestClosesBefore(t *testing.T) {
	v, _ := New(4.0)
	if !v.ClosesBefore(5.0) {
		t.Fatal("should be closed after close time")
	}
	if v.ClosesBefore(1.0) {
		t.Fatal("should be open before close time")
	}
}

func TestOpeningGap(t *testing.T) {
	v, _ := New(4.0)
	g := v.OpeningGap(0, 4)
	if math.Abs(g-1) > 1e-12 {
		t.Fatalf("gap want 1, got %v", g)
	}
}

func TestCompareWith(t *testing.T) {
	a, _ := New(4.0)
	b, _ := New(2.0)
	if a.CompareWith(b, 1.0) <= 0 {
		t.Fatal("different close times should differ")
	}
}

func TestOpens(t *testing.T) {
	v, _ := WithOpening(4.0, 0.8)
	if math.Abs(v.Opens()-0.8) > 1e-12 {
		t.Fatalf("opens want 0.8, got %v", v.Opens())
	}
}
