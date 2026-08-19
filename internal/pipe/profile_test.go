package pipe

import (
	"math"
	"testing"
)

func TestLineProfile(t *testing.T) {
	p := LineProfile(1000, 50, 1.5, 5)
	if len(p) != 5 {
		t.Fatalf("want 5, got %d", len(p))
	}
	if p[0].X != 0 || p[4].X != 1000 {
		t.Fatalf("endpoints wrong: %v %v", p[0].X, p[4].X)
	}
}

func TestMaxHeadProfile(t *testing.T) {
	p := LineProfile(100, 50, 1, 5)
	p[2].Head = 200
	if MaxHeadProfile(p) != 200 {
		t.Fatal("max head wrong")
	}
}

func TestMaxVelProfile(t *testing.T) {
	p := LineProfile(100, 50, 1, 5)
	p[1].Velocity = -5
	if MaxVelProfile(p) != 5 {
		t.Fatal("max vel should use abs")
	}
}

func TestProfileAt(t *testing.T) {
	p := LineProfile(100, 50, 1, 5)
	found, ok := ProfileAt(p, 50)
	if !ok || found.Head != 50 {
		t.Fatalf("ProfileAt failed: %+v %v", found, ok)
	}
}

func TestSliceProfiles(t *testing.T) {
	p := LineProfile(100, 50, 1, 5)
	s := SliceProfiles(p, 25, 75)
	if len(s) == 0 {
		t.Fatal("slice should not be empty")
	}
	for _, item := range s {
		if item.X < 25 || item.X > 75 {
			t.Fatalf("slice out of range: %v", item.X)
		}
	}
}

func TestCountProfiles(t *testing.T) {
	p := LineProfile(100, 50, 1, 7)
	if CountProfiles(p) != 7 {
		t.Fatal("count wrong")
	}
}

func TestInitialProfile(t *testing.T) {
	pp, _ := NewPipe(100, 0.5, 1000, 0)
	prof := pp.InitialProfile(4)
	if len(prof) != 4 {
		t.Fatal("initial profile wrong")
	}
	_ = math.Abs(0.0)
}
