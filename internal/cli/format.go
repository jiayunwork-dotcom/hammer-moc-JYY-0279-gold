package cli

import (
	"fmt"
	"io"
	"strings"
)

func FormatValveSummary(res interface{ ValveHead() []float64 }, n int) string {
	var b strings.Builder
	b.WriteString("time,valve_head\n")
	// generic formatter: caller casts for real data
	return b.String()
}

func PrintHistory(w io.Writer, times, heads []float64, stride int) {
	if stride <= 0 {
		stride = 1
	}
	for i := 0; i < len(times); i += stride {
		fmt.Fprintf(w, "%.3f %.6f\n", times[i], heads[i])
	}
}

func PrintProfileTable(w io.Writer, times []float64, positions []float64, heads [][]float64) {
	// heads is [time][node]
	if len(times) == 0 || len(heads) == 0 {
		return
	}
	for i, t := range times {
		fmt.Fprintf(w, "t=%.3f", t)
		for j, h := range heads[i] {
			fmt.Fprintf(w, " x%.0f=%.3f", positions[j], h)
		}
		fmt.Fprintln(w)
	}
}

func PrintPeakLine(w io.Writer, peak, joukowski float64) {
	ratio := 0.0
	if joukowski > 0 {
		ratio = peak / joukowski
	}
	fmt.Fprintf(w, "peak %.3f m (%.3f x Joukowski)\n", peak, ratio)
}

func PrintSeparator(w io.Writer) {
	fmt.Fprintln(w, "------------------------------")
}

func SanitizeFlag(name string) string {
	return strings.TrimLeft(name, "-")
}

func FlagValue(args []string, name string) (string, bool) {
	for i := 0; i < len(args); i++ {
		if args[i] == name && i+1 < len(args) {
			return args[i+1], true
		}
	}
	return "", false
}
