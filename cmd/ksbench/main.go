// Command ksbench measures the engine against the budgets in
// tests/perf/budgets.json on a generated schedule.
//
//	ksbench [-budgets tests/perf/budgets.json] [-runs 5] [-strict]
//
// Measurements whose feature is not built yet are reported as TODO. With
// -strict the command fails if any measurement is over budget or TODO.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"

	"keystone/internal/cpm"
	"keystone/internal/errs"
	"keystone/internal/gen"
	"keystone/internal/level"
	"keystone/internal/projfile"
)

type budgets struct {
	Activities int              `json:"activities"`
	Seed       int64            `json:"seed"`
	Budgets    map[string]int64 `json:"budgets_ms"`
}

type result struct {
	name   string
	median time.Duration
	err    error
}

func main() {
	path := flag.String("budgets", "tests/perf/budgets.json", "budget file")
	runs := flag.Int("runs", 5, "repetitions per measurement; the median is reported")
	strict := flag.Bool("strict", false, "fail on any TODO or over-budget measurement")
	flag.Parse()

	b, err := readBudgets(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ksbench:", err)
		os.Exit(2)
	}
	full := gen.Generate(gen.Defaults(b.Activities, b.Seed))
	fsOpt := gen.Defaults(b.Activities, b.Seed)
	fsOpt.FSOnly = true
	fsOnly := gen.Generate(fsOpt)
	var encoded bytes.Buffer
	if err := projfile.Write(&encoded, full); err != nil {
		fmt.Fprintln(os.Stderr, "ksbench:", err)
		os.Exit(2)
	}

	measures := map[string]func() error{
		"load_project_file": func() error {
			_, err := projfile.Read(bytes.NewReader(encoded.Bytes()))
			return err
		},
		"save_project_file": func() error {
			var buf bytes.Buffer
			return projfile.Write(&buf, full)
		},
		"cpm_fs_only": func() error {
			_, err := cpm.Schedule(fsOnly, cpm.Options{})
			return err
		},
		"cpm_full": func() error {
			_, err := cpm.Schedule(full, cpm.Options{})
			return err
		},
		"cpm_full_plus_levelling": func() error {
			res, err := cpm.Schedule(full, cpm.Options{})
			if err != nil {
				return err
			}
			return level.Level(full, res, level.Options{Rules: level.DefaultRules})
		},
		"incremental_reschedule_one_edit": func() error {
			return errs.NotImplemented("KS-095", "incremental rescheduling")
		},
		"api_schedule_roundtrip": func() error {
			return errs.NotImplemented("KS-112", "measured end to end by the HTTP API benchmark")
		},
	}

	names := make([]string, 0, len(b.Budgets))
	for n := range b.Budgets {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Printf("ksbench: %d activities, seed %d, %d runs each\n\n", b.Activities, b.Seed, *runs)
	fmt.Printf("%-34s %10s %10s  %s\n", "measurement", "median", "budget", "status")
	bad := 0
	for _, n := range names {
		fn, ok := measures[n]
		if !ok {
			fmt.Printf("%-34s %10s %10dms  UNKNOWN\n", n, "-", b.Budgets[n])
			bad++
			continue
		}
		r := measure(n, fn, *runs)
		budget := time.Duration(b.Budgets[n]) * time.Millisecond
		switch {
		case errors.Is(r.err, errs.ErrNotImplemented):
			fmt.Printf("%-34s %10s %10dms  TODO [%s]\n", n, "-", b.Budgets[n], errs.TaskOf(r.err))
			bad++
		case r.err != nil:
			fmt.Printf("%-34s %10s %10dms  ERROR %v\n", n, "-", b.Budgets[n], r.err)
			bad++
		case r.median > budget:
			fmt.Printf("%-34s %10s %10dms  OVER\n", n, r.median.Round(time.Millisecond), b.Budgets[n])
			bad++
		default:
			fmt.Printf("%-34s %10s %10dms  ok\n", n, r.median.Round(time.Millisecond), b.Budgets[n])
		}
	}
	if *strict && bad > 0 {
		fmt.Fprintf(os.Stderr, "\nksbench: %d measurements not within budget\n", bad)
		os.Exit(1)
	}
}

func measure(name string, fn func() error, runs int) result {
	var times []time.Duration
	for i := 0; i < runs; i++ {
		start := time.Now()
		if err := fn(); err != nil {
			return result{name: name, err: err}
		}
		times = append(times, time.Since(start))
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	return result{name: name, median: times[len(times)/2]}
}

func readBudgets(path string) (*budgets, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var b budgets
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if b.Activities <= 0 || len(b.Budgets) == 0 {
		return nil, fmt.Errorf("%s: needs activities and budgets_ms", path)
	}
	return &b, nil
}
