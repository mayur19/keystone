// Package projfile reads and writes the Keystone project file format
// (SPEC section 3), a JSON document with format "keystone-project".
package projfile

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"keystone/internal/model"
)

// Format and Version identify the file format.
const (
	Format  = "keystone-project"
	Version = 1
)

// File is the JSON shape of a project file. It is exported so that test
// fixtures can embed it.
type File struct {
	Format          string         `json:"format"`
	Version         int            `json:"version"`
	Name            string         `json:"name"`
	Start           string         `json:"start"`
	DataDate        string         `json:"data_date,omitempty"`
	DefaultCalendar string         `json:"default_calendar"`
	Calendars       []Calendar     `json:"calendars"`
	Resources       []Resource     `json:"resources,omitempty"`
	Activities      []Activity     `json:"activities"`
	Relationships   []Relationship `json:"relationships"`
	Settings        *Settings      `json:"settings,omitempty"`
}

// Calendar is the JSON form of model.CalendarDef. Week maps three-letter
// weekday names (mon, tue, ...) to lists of ["HH:MM","HH:MM"] intervals.
type Calendar struct {
	ID         string                 `json:"id"`
	Name       string                 `json:"name,omitempty"`
	Week       map[string][][2]string `json:"week"`
	Exceptions []Exception            `json:"exceptions,omitempty"`
}

// Exception overrides one date of a calendar.
type Exception struct {
	Date string      `json:"date"`
	Work [][2]string `json:"work"`
}

// Resource is the JSON form of model.Resource.
type Resource struct {
	ID       string  `json:"id"`
	Name     string  `json:"name,omitempty"`
	MaxUnits float64 `json:"max_units"`
	Calendar string  `json:"calendar,omitempty"`
}

// Activity is the JSON form of model.Activity. Durations are in hours.
type Activity struct {
	ID         string       `json:"id"`
	Name       string       `json:"name,omitempty"`
	Type       string       `json:"type,omitempty"`
	DurationH  float64      `json:"duration_h"`
	Calendar   string       `json:"calendar,omitempty"`
	WBS        string       `json:"wbs,omitempty"`
	Priority   int          `json:"priority,omitempty"`
	Constraint *Constraint  `json:"constraint,omitempty"`
	Progress   *Progress    `json:"progress,omitempty"`
	Resources  []Assignment `json:"resources,omitempty"`
}

// Constraint is the JSON form of model.Constraint.
type Constraint struct {
	Type string `json:"type"`
	Date string `json:"date,omitempty"`
}

// Progress is the JSON form of model.Progress.
type Progress struct {
	ActualStart  string  `json:"actual_start,omitempty"`
	ActualFinish string  `json:"actual_finish,omitempty"`
	RemainingH   float64 `json:"remaining_h"`
}

// Assignment is the JSON form of model.Assignment.
type Assignment struct {
	Resource string  `json:"resource"`
	Units    float64 `json:"units"`
}

// Relationship is the JSON form of model.Relationship. Lag is in hours.
type Relationship struct {
	Pred        string  `json:"pred"`
	Succ        string  `json:"succ"`
	Type        string  `json:"type,omitempty"`
	LagH        float64 `json:"lag_h,omitempty"`
	LagCalendar string  `json:"lag_calendar,omitempty"`
}

// Settings is the JSON form of model.Settings.
type Settings struct {
	LagCalendar      string `json:"lag_calendar,omitempty"`
	ProgressLogic    string `json:"progress_logic,omitempty"`
	LevelWithinFloat bool   `json:"level_within_float,omitempty"`
	Level            bool   `json:"level,omitempty"`
}

var weekdayNames = [7]string{"sun", "mon", "tue", "wed", "thu", "fri", "sat"}

// Load reads and converts a project file from disk.
func Load(path string) (*model.Project, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return p, nil
}

// Read decodes a project file from r.
func Read(r io.Reader) (*model.Project, error) {
	var f File
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return ToModel(&f)
}

// Save writes p to path, replacing the file atomically.
func Save(path string, p *model.Project) error {
	tmp := path + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := Write(out, p); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// Write encodes p as an indented project file.
func Write(w io.Writer, p *model.Project) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(FromModel(p))
}

// ToModel converts the JSON form into the model, reporting the first
// malformed field it finds.
func ToModel(f *File) (*model.Project, error) {
	if f.Format != Format {
		return nil, fmt.Errorf("format is %q, want %q", f.Format, Format)
	}
	if f.Version != Version {
		return nil, fmt.Errorf("unsupported version %d", f.Version)
	}
	p := &model.Project{Name: f.Name, DefaultCalendar: f.DefaultCalendar}
	var err error
	if p.Start, err = parseTime(f.Start); err != nil {
		return nil, fmt.Errorf("start: %w", err)
	}
	if f.DataDate != "" {
		if p.DataDate, err = parseTime(f.DataDate); err != nil {
			return nil, fmt.Errorf("data_date: %w", err)
		}
	}
	for _, c := range f.Calendars {
		def := model.CalendarDef{ID: c.ID, Name: c.Name}
		for name, ivs := range c.Week {
			wd := weekdayIndex(name)
			if wd < 0 {
				return nil, fmt.Errorf("calendar %q: unknown weekday %q", c.ID, name)
			}
			if def.Week[wd], err = parseIntervals(ivs); err != nil {
				return nil, fmt.Errorf("calendar %q %s: %w", c.ID, name, err)
			}
		}
		for _, ex := range c.Exceptions {
			d, err := time.Parse(model.DateLayout, ex.Date)
			if err != nil {
				return nil, fmt.Errorf("calendar %q exception: %w", c.ID, err)
			}
			work, err := parseIntervals(ex.Work)
			if err != nil {
				return nil, fmt.Errorf("calendar %q exception %s: %w", c.ID, ex.Date, err)
			}
			def.Exceptions = append(def.Exceptions, model.Exception{Date: d, Work: work})
		}
		p.Calendars = append(p.Calendars, def)
	}
	for _, r := range f.Resources {
		p.Resources = append(p.Resources, model.Resource{ID: r.ID, Name: r.Name, MaxUnits: r.MaxUnits, Calendar: r.Calendar})
	}
	for _, a := range f.Activities {
		ma := model.Activity{
			ID: a.ID, Name: a.Name, Type: model.ActivityType(a.Type), Duration: hoursToMinutes(a.DurationH),
			Calendar: a.Calendar, WBS: a.WBS, Priority: a.Priority,
		}
		if ma.Type == "" {
			ma.Type = model.Task
		}
		switch ma.Type {
		case model.Task, model.StartMilestone, model.FinishMilestone, model.LevelOfEffort:
		default:
			return nil, fmt.Errorf("activity %q: unknown type %q", a.ID, a.Type)
		}
		if a.Constraint != nil {
			c := &model.Constraint{Type: model.ConstraintType(a.Constraint.Type)}
			if a.Constraint.Date != "" {
				if c.Date, err = parseTime(a.Constraint.Date); err != nil {
					return nil, fmt.Errorf("activity %q constraint: %w", a.ID, err)
				}
			}
			ma.Constraint = c
		}
		if a.Progress != nil {
			pr := &model.Progress{Remaining: hoursToMinutes(a.Progress.RemainingH)}
			if a.Progress.ActualStart != "" {
				if pr.ActualStart, err = parseTime(a.Progress.ActualStart); err != nil {
					return nil, fmt.Errorf("activity %q actual_start: %w", a.ID, err)
				}
			}
			if a.Progress.ActualFinish != "" {
				if pr.ActualFinish, err = parseTime(a.Progress.ActualFinish); err != nil {
					return nil, fmt.Errorf("activity %q actual_finish: %w", a.ID, err)
				}
			}
			ma.Progress = pr
		}
		for _, as := range a.Resources {
			ma.Resources = append(ma.Resources, model.Assignment{Resource: as.Resource, Units: as.Units})
		}
		p.Activities = append(p.Activities, ma)
	}
	for _, r := range f.Relationships {
		t := model.RelType(r.Type)
		if t == "" {
			t = model.FS
		}
		p.Relationships = append(p.Relationships, model.Relationship{
			Pred: r.Pred, Succ: r.Succ, Type: t, Lag: hoursToMinutes(r.LagH), LagCalendar: r.LagCalendar,
		})
	}
	p.Settings = model.Settings{LagCalendar: model.LagPredecessor, ProgressLogic: model.RetainedLogic}
	if s := f.Settings; s != nil {
		if s.LagCalendar != "" {
			p.Settings.LagCalendar = model.LagCalendarRule(s.LagCalendar)
		}
		if s.ProgressLogic != "" {
			p.Settings.ProgressLogic = model.ProgressLogic(s.ProgressLogic)
		}
		p.Settings.LevelWithinFloat = s.LevelWithinFloat
		p.Settings.Level = s.Level
	}
	switch p.Settings.LagCalendar {
	case model.LagPredecessor, model.LagSuccessor, model.Lag24Hour, model.LagProject:
	default:
		return nil, fmt.Errorf("settings: unknown lag_calendar %q", p.Settings.LagCalendar)
	}
	switch p.Settings.ProgressLogic {
	case model.RetainedLogic, model.ProgressOverride:
	default:
		return nil, fmt.Errorf("settings: unknown progress_logic %q", p.Settings.ProgressLogic)
	}
	return p, nil
}

// FromModel converts the model into its JSON form.
func FromModel(p *model.Project) *File {
	f := &File{
		Format: Format, Version: Version, Name: p.Name, Start: formatTime(p.Start),
		DefaultCalendar: p.DefaultCalendar, Calendars: []Calendar{}, Activities: []Activity{}, Relationships: []Relationship{},
	}
	if !p.DataDate.IsZero() {
		f.DataDate = formatTime(p.DataDate)
	}
	for _, c := range p.Calendars {
		jc := Calendar{ID: c.ID, Name: c.Name, Week: map[string][][2]string{}}
		for wd, ivs := range c.Week {
			if len(ivs) > 0 {
				jc.Week[weekdayNames[wd]] = formatIntervals(ivs)
			}
		}
		for _, ex := range c.Exceptions {
			jc.Exceptions = append(jc.Exceptions, Exception{Date: ex.Date.Format(model.DateLayout), Work: formatIntervals(ex.Work)})
		}
		f.Calendars = append(f.Calendars, jc)
	}
	for _, r := range p.Resources {
		f.Resources = append(f.Resources, Resource{ID: r.ID, Name: r.Name, MaxUnits: r.MaxUnits, Calendar: r.Calendar})
	}
	for _, a := range p.Activities {
		ja := Activity{
			ID: a.ID, Name: a.Name, DurationH: minutesToHours(a.Duration), Calendar: a.Calendar, WBS: a.WBS, Priority: a.Priority,
		}
		if a.Type != model.Task {
			ja.Type = string(a.Type)
		}
		if c := a.Constraint; c != nil {
			ja.Constraint = &Constraint{Type: string(c.Type)}
			if !c.Date.IsZero() {
				ja.Constraint.Date = formatTime(c.Date)
			}
		}
		if pr := a.Progress; pr != nil {
			jp := &Progress{RemainingH: minutesToHours(pr.Remaining)}
			if !pr.ActualStart.IsZero() {
				jp.ActualStart = formatTime(pr.ActualStart)
			}
			if !pr.ActualFinish.IsZero() {
				jp.ActualFinish = formatTime(pr.ActualFinish)
			}
			ja.Progress = jp
		}
		for _, as := range a.Resources {
			ja.Resources = append(ja.Resources, Assignment{Resource: as.Resource, Units: as.Units})
		}
		f.Activities = append(f.Activities, ja)
	}
	for _, r := range p.Relationships {
		f.Relationships = append(f.Relationships, Relationship{
			Pred: r.Pred, Succ: r.Succ, Type: string(r.Type), LagH: minutesToHours(r.Lag), LagCalendar: r.LagCalendar,
		})
	}
	s := p.Settings
	if (s.LagCalendar != "" && s.LagCalendar != model.LagPredecessor) ||
		(s.ProgressLogic != "" && s.ProgressLogic != model.RetainedLogic) || s.LevelWithinFloat || s.Level {
		f.Settings = &Settings{LagCalendar: string(s.LagCalendar), ProgressLogic: string(s.ProgressLogic),
			LevelWithinFloat: s.LevelWithinFloat, Level: s.Level}
	}
	return f
}

func weekdayIndex(name string) int {
	for i, n := range weekdayNames {
		if n == strings.ToLower(name) {
			return i
		}
	}
	return -1
}

func parseTime(s string) (time.Time, error) {
	return time.Parse(model.TimeLayout, s)
}

func formatTime(t time.Time) string { return t.UTC().Format(model.TimeLayout) }

func parseClock(s string) (int, error) {
	h, m, ok := strings.Cut(s, ":")
	if !ok {
		return 0, fmt.Errorf("bad clock time %q", s)
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hh < 0 || hh > 24 || mm < 0 || mm > 59 || (hh == 24 && mm != 0) {
		return 0, fmt.Errorf("bad clock time %q", s)
	}
	return hh*60 + mm, nil
}

func parseIntervals(in [][2]string) ([]model.Interval, error) {
	out := make([]model.Interval, 0, len(in))
	for _, pair := range in {
		s, err := parseClock(pair[0])
		if err != nil {
			return nil, err
		}
		e, err := parseClock(pair[1])
		if err != nil {
			return nil, err
		}
		out = append(out, model.Interval{Start: s, End: e})
	}
	return out, nil
}

func formatIntervals(ivs []model.Interval) [][2]string {
	out := make([][2]string, 0, len(ivs))
	for _, iv := range ivs {
		out = append(out, [2]string{clock(iv.Start), clock(iv.End)})
	}
	return out
}

func clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

func hoursToMinutes(h float64) int { return int(math.Round(h * 60)) }

func minutesToHours(m int) float64 { return float64(m) / 60 }
