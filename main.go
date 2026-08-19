package main

import (
	"fmt"
	"os"

	"hammer-moc/internal/cli"
)

const usage = `hammer-moc — method of characteristics water hammer solver

usage:
  hammer-moc run [flags] [file]
    simulate water hammer on a single pipe

flags:
  -f, --file <path>   read JSON from a file (default: stdin)
  -h, --help          show this help

input JSON:
  { "length": 1000, "diameter": 0.5, "wave_speed": 1000,
    "friction": 0.02, "reservoir_head": 50, "initial_velocity": 1.5,
    "close_time": 0.1, "segments": 20 }

prints valve head history summary, Joukowski ratio and wave period.

examples:
  hammer-moc run example/instant.json
  hammer-moc run example/slow.json
  cat example/instant.json | hammer-moc run`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	switch cmd {
	case "run":
		os.Exit(cli.RunMoc(args, os.Stdout, os.Stderr))
	case "-h", "--help", "help":
		fmt.Println(usage)
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s\n", cmd, usage)
		os.Exit(2)
	}
}
