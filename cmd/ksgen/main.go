// Command ksgen writes a generated schedule as a Keystone project file.
//
//	ksgen -n 10000 -seed 42 [-fs-only] [-window 300] -o big.json
package main

import (
	"flag"
	"fmt"
	"os"

	"keystone/internal/gen"
	"keystone/internal/projfile"
)

func main() {
	n := flag.Int("n", 10000, "number of activities")
	seed := flag.Int64("seed", 1, "random seed; the same seed gives the same file")
	fsOnly := flag.Bool("fs-only", false, "finish-to-start links on one calendar only")
	window := flag.Int("window", 300, "how far back a predecessor may be, in activities")
	out := flag.String("o", "", "output file (default: stdout)")
	flag.Parse()
	if *n < 2 {
		fmt.Fprintln(os.Stderr, "ksgen: -n must be at least 2")
		os.Exit(2)
	}
	opt := gen.Defaults(*n, *seed)
	opt.FSOnly = *fsOnly
	opt.Window = *window
	p := gen.Generate(opt)
	var err error
	if *out == "" {
		err = projfile.Write(os.Stdout, p)
	} else {
		err = projfile.Save(*out, p)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ksgen:", err)
		os.Exit(1)
	}
}
