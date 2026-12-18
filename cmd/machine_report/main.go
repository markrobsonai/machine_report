package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "machine_report: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fmt.Fprintln(os.Stdout, "machine_report: convert machine output JSON to laid out reports")
	if len(args) > 0 {
		fmt.Fprintf(os.Stdout, "args: %v\n", args)
	}
	return nil
}
