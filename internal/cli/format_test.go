package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintHistory(t *testing.T) {
	var buf bytes.Buffer
	PrintHistory(&buf, []float64{0, 0.1, 0.2}, []float64{50, 200, 180}, 1)
	if !strings.Contains(buf.String(), "0.100 200.000000") {
		t.Fatalf("history output wrong:\n%s", buf.String())
	}
}

func TestPrintPeakLine(t *testing.T) {
	var buf bytes.Buffer
	PrintPeakLine(&buf, 200, 152.9)
	if !strings.Contains(buf.String(), "peak 200.000") {
		t.Fatalf("peak line wrong:\n%s", buf.String())
	}
}

func TestSanitizeFlag(t *testing.T) {
	if SanitizeFlag("--file") != "file" {
		t.Fatal("sanitize failed")
	}
}

func TestFlagValue(t *testing.T) {
	v, ok := FlagValue([]string{"-f", "x.json"}, "-f")
	if !ok || v != "x.json" {
		t.Fatalf("flag value failed: %v %v", v, ok)
	}
	_, ok = FlagValue([]string{"-f"}, "-f")
	if ok {
		t.Fatal("missing value should fail")
	}
}

func TestPrintSeparator(t *testing.T) {
	var buf bytes.Buffer
	PrintSeparator(&buf)
	if !strings.Contains(buf.String(), "----") {
		t.Fatal("separator missing")
	}
}

func TestFormatValveSummary(t *testing.T) {
	// the generic formatter returns a header
	s := FormatValveSummary(nil, 5)
	if !strings.Contains(s, "time,valve_head") {
		t.Fatal("summary header missing")
	}
}
