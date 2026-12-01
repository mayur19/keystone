// Command ksconform runs the hand-verified reference schedules and reports
// how many the engine reproduces exactly.
//
//	ksconform [-dir tests/reference] [-v] [-json] [-min N]
//
// It exits non-zero only when fixtures cannot be loaded, or when -min is
// given and fewer than N cases pass.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"keystone/internal/conform"
)

func main() {
	dir := flag.String("dir", "tests/reference", "directory of reference fixtures")
	verbose := flag.Bool("v", false, "list every case, not only failures")
	asJSON := flag.Bool("json", false, "print the report as JSON")
	min := flag.Int("min", 0, "fail if fewer than this many cases pass")
	flag.Parse()

	cases, err := conform.LoadDir(*dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ksconform:", err)
		os.Exit(2)
	}
	rep := conform.Run(cases)
	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(rep)
	} else {
		fmt.Print(conform.Format(rep, *verbose))
	}
	if rep.Passed < *min {
		fmt.Fprintf(os.Stderr, "ksconform: %d passed, need at least %d\n", rep.Passed, *min)
		os.Exit(1)
	}
}
