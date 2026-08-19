package cli

import (
	"fmt"
	"io"

	"hammer-moc/internal/moc"
)

func RunMoc(args []string, stdout, stderr io.Writer) int {
	var path string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-f", "--file":
			if i+1 < len(args) {
				i++
				path = args[i]
			}
		case "-h", "--help":
			fmt.Fprintln(stdout, usage)
			return 0
		default:
			if path == "" {
				path = args[i]
			}
		}
	}
	var in Input
	var err error
	if path != "" {
		in, err = ReadFile(path)
	} else {
		in, err = ReadStdin()
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := in.Validate(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	cfg, err := in.ToSimConfig()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	res, err := cfg.Run()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	writeResult(stdout, res)
	return 0
}

func writeResult(w io.Writer, res moc.SimResult) {
	fmt.Fprintf(w, "peak_valve_head %.6f m\n", res.PeakValveHead)
	fmt.Fprintf(w, "peak_time       %.6f s\n", res.PeakTime)
	fmt.Fprintf(w, "joukowski_dH    %.6f m\n", res.Joukowski)
	fmt.Fprintf(w, "peak/joukowski  %.6f\n", moc.PeakRatioToJoukowski(res))
	fmt.Fprintf(w, "wave_period     %.6f s\n", res.PipePeriod)
	fmt.Fprintf(w, "second_peak     %.6f s\n", res.SecondPeakTime)
	fmt.Fprintf(w, "final_valve_H   %.6f m\n", res.FinalState.H[len(res.FinalState.H)-1])
	fmt.Fprintf(w, "final_valve_V   %.6f m/s\n", res.FinalState.V[len(res.FinalState.V)-1])
}

const usage = `usage: hammer-moc run [-f <file>]

method of characteristics water hammer on a single pipe.
fields: length, diameter, wave_speed, friction, reservoir_head,
initial_velocity, close_time, segments. prints valve head history summary.`
