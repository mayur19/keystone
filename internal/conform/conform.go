// Package conform runs the hand-verified reference schedules in
// tests/reference against the engine and reports what matches.
//
// Each fixture is a JSON file holding a complete project, the expected dates
// and floats for some or all activities, and notes showing how the expected
// values were worked out by hand. A case passes only if every expected value
// matches exactly.
package conform

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"keystone/internal/cpm"
	"keystone/internal/errs"
	"keystone/internal/level"
	"keystone/internal/model"
	"keystone/internal/projfile"
)

// Expect lists expected values for one activity. Empty or nil fields are
// not checked.
type Expect struct {
	ES     string   `json:"es,omitempty"`
	EF     string   `json:"ef,omitempty"`
	LS     string   `json:"ls,omitempty"`
	LF     string   `json:"lf,omitempty"`
	Start  string   `json:"start,omitempty"`
	Finish string   `json:"finish,omitempty"`
	TFH    *float64 `json:"tf_h,omitempty"`
	FFH    *float64 `json:"ff_h,omitempty"`
}

// Case is one reference schedule.
type Case struct {
	ID      string            `json:"id"`
	Title   string            `json:"title"`
	Area    string            `json:"area"`
	Spec    []string          `json:"spec"`
	Notes   []string          `json:"notes"`
	Project projfile.File     `json:"project"`
	Expect  map[string]Expect `json:"expect"`
	Finish  string            `json:"project_finish,omitempty"`
	path    string
}

// Status is the outcome of running a case.
type Status string

const (
	Pass           Status = "PASS"
	Fail           Status = "FAIL"
	NotImplemented Status = "TODO"
	Error          Status = "ERROR"
)

// Outcome is the result for one case.
type Outcome struct {
	Case       string   `json:"case"`
	Title      string   `json:"title"`
	Area       string   `json:"area"`
	Status     Status   `json:"status"`
	Task       string   `json:"task,omitempty"`
	Mismatches []string `json:"mismatches,omitempty"`
	Err        string   `json:"error,omitempty"`
}

// Report summarises a full run.
type Report struct {
	Total    int       `json:"total"`
	Passed   int       `json:"passed"`
	Outcomes []Outcome `json:"outcomes"`
}

// LoadDir reads every *.json fixture in dir, sorted by case ID.
func LoadDir(dir string) ([]Case, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	var cases []Case
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var c Case
		dec := json.NewDecoder(strings.NewReader(string(b)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		c.path = p
		if c.ID == "" || len(c.Expect) == 0 {
			return nil, fmt.Errorf("%s: fixture needs an id and at least one expectation", p)
		}
		cases = append(cases, c)
	}
	sort.Slice(cases, func(i, j int) bool { return cases[i].ID < cases[j].ID })
	return cases, nil
}

// Run executes every case and returns the report.
func Run(cases []Case) Report {
	rep := Report{Total: len(cases)}
	for _, c := range cases {
		o := RunCase(c)
		if o.Status == Pass {
			rep.Passed++
		}
		rep.Outcomes = append(rep.Outcomes, o)
	}
	return rep
}

// RunCase executes one case.
func RunCase(c Case) Outcome {
	o := Outcome{Case: c.ID, Title: c.Title, Area: c.Area}
	p, err := projfile.ToModel(&c.Project)
	if err != nil {
		o.Status, o.Err = Error, err.Error()
		return o
	}
	res, err := schedule(p)
	if err != nil {
		if errors.Is(err, errs.ErrNotImplemented) {
			o.Status, o.Task, o.Err = NotImplemented, errs.TaskOf(err), err.Error()
		} else {
			o.Status, o.Err = Error, err.Error()
		}
		return o
	}
	o.Mismatches = compare(p, res, c)
	if len(o.Mismatches) == 0 {
		o.Status = Pass
	} else {
		o.Status = Fail
	}
	return o
}

func schedule(p *model.Project) (*cpm.Result, error) {
	levelReq := p.Settings.Level
	if levelReq {
		// Levelling is a separate stage; schedule without it first.
		p.Settings.Level = false
	}
	res, err := cpm.Schedule(p, cpm.Options{})
	if err != nil {
		return nil, err
	}
	if levelReq {
		if err := level.Level(p, res, level.Options{Rules: level.DefaultRules, WithinFloat: p.Settings.LevelWithinFloat}); err != nil {
			return nil, err
		}
	}
	return res, nil
}

func compare(p *model.Project, res *cpm.Result, c Case) []string {
	var out []string
	idx := p.ActivityIndex()
	ids := make([]string, 0, len(c.Expect))
	for id := range c.Expect {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		e := c.Expect[id]
		i, ok := idx[id]
		if !ok {
			out = append(out, fmt.Sprintf("%s: activity not in project", id))
			continue
		}
		d := res.Dates[i]
		chk := func(field, want string, got time.Time) {
			if want == "" {
				return
			}
			if g := got.Format(model.TimeLayout); g != want {
				out = append(out, fmt.Sprintf("%s.%s = %s, want %s", id, field, g, want))
			}
		}
		chk("es", e.ES, d.ES)
		chk("ef", e.EF, d.EF)
		chk("ls", e.LS, d.LS)
		chk("lf", e.LF, d.LF)
		chk("start", e.Start, d.Start)
		chk("finish", e.Finish, d.Finish)
		chkF := func(field string, want *float64, gotMin int) {
			if want == nil {
				return
			}
			if g := float64(gotMin) / 60; g != *want {
				out = append(out, fmt.Sprintf("%s.%s = %gh, want %gh", id, field, g, *want))
			}
		}
		chkF("tf", e.TFH, d.TotalFloat)
		chkF("ff", e.FFH, d.FreeFloat)
	}
	if c.Finish != "" {
		if g := res.Finish.Format(model.TimeLayout); g != c.Finish {
			out = append(out, fmt.Sprintf("project finish = %s, want %s", g, c.Finish))
		}
	}
	return out
}

// Format renders a human-readable report.
func Format(rep Report, verbose bool) string {
	var b strings.Builder
	byArea := map[string][2]int{}
	for _, o := range rep.Outcomes {
		v := byArea[o.Area]
		v[1]++
		if o.Status == Pass {
			v[0]++
		}
		byArea[o.Area] = v
		if verbose || o.Status == Fail || o.Status == Error {
			fmt.Fprintf(&b, "%-5s %-7s %s", o.Status, o.Case, o.Title)
			if o.Task != "" {
				fmt.Fprintf(&b, "  [%s]", o.Task)
			}
			b.WriteString("\n")
			for _, m := range o.Mismatches {
				fmt.Fprintf(&b, "        %s\n", m)
			}
			if o.Err != "" && o.Status == Error {
				fmt.Fprintf(&b, "        %s\n", o.Err)
			}
		}
	}
	areas := make([]string, 0, len(byArea))
	for a := range byArea {
		areas = append(areas, a)
	}
	sort.Strings(areas)
	b.WriteString("\nby area:\n")
	for _, a := range areas {
		v := byArea[a]
		fmt.Fprintf(&b, "  %-12s %3d / %d\n", a, v[0], v[1])
	}
	fmt.Fprintf(&b, "\nreference schedules: %d / %d passed\n", rep.Passed, rep.Total)
	return b.String()
}
