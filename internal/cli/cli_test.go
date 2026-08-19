package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunMocExample(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunMoc([]string{"../../example/instant.json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, errBuf.String())
	}
	for _, want := range []string{"peak_valve_head", "joukowski_dH", "peak/joukowski"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("output missing %q: %s", want, out.String())
		}
	}
}

func TestRunMocStdin(t *testing.T) {
	input := `{"length":1000,"diameter":0.5,"wave_speed":1000,"friction":0.02,
	          "reservoir_head":50,"initial_velocity":1.5,"close_time":0.1,"segments":20}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	var out, errBuf bytes.Buffer
	code := RunMoc([]string{}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "peak/joukowski") {
		t.Fatalf("missing peak ratio:\n%s", out.String())
	}
}

func TestRunMocRejectsMissingHead(t *testing.T) {
	input := `{"length":1000,"diameter":0.5,"wave_speed":1000,
	          "initial_velocity":1.5,"close_time":0.1}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	var out, errBuf bytes.Buffer
	code := RunMoc([]string{}, &out, &errBuf)
	if code == 0 {
		t.Fatal("missing reservoir head should exit non-zero")
	}
}

func TestRunMocRejectsZeroWaveSpeed(t *testing.T) {
	input := `{"length":1000,"diameter":0.5,"wave_speed":0,
	          "reservoir_head":50,"initial_velocity":1.5,"close_time":0.1}`
	old := stdinOverride
	stdinOverride = strings.NewReader(input)
	defer func() { stdinOverride = old }()

	var out, errBuf bytes.Buffer
	code := RunMoc([]string{}, &out, &errBuf)
	if code == 0 {
		t.Fatal("zero wave speed should exit non-zero")
	}
}

func TestRunMocSlowClose(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunMoc([]string{"-f", "../../example/slow.json"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "peak_valve_head") {
		t.Fatalf("missing output:\n%s", out.String())
	}
}

func TestRunMocUnknownFile(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := RunMoc([]string{"-f", "../../example/nope.json"}, &out, &errBuf)
	if code == 0 {
		t.Fatal("missing file should exit non-zero")
	}
}
