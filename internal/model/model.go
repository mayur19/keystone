// Package model holds the in-memory project model: activities, relationships,
// calendars, constraints, resources and progress. It contains no scheduling
// logic; see package cpm and package level for that.
package model

import (
	"fmt"
	"time"
)

// TimeLayout is the textual form of every date-time in Keystone files.
// Times are wall-clock times without a zone; the engine treats them as UTC.
const TimeLayout = "2006-01-02T15:04"

// DateLayout is used for calendar exceptions, which apply to whole days.
const DateLayout = "2006-01-02"

// RelType is the kind of logic link between two activities.
type RelType string

const (
	FS RelType = "FS" // finish-to-start
	SS RelType = "SS" // start-to-start
	FF RelType = "FF" // finish-to-finish
	SF RelType = "SF" // start-to-finish
)

// Valid reports whether r is one of the four relationship types.
func (r RelType) Valid() bool {
	switch r {
	case FS, SS, FF, SF:
		return true
	}
	return false
}

// ActivityType distinguishes ordinary tasks from milestones.
type ActivityType string

const (
	Task            ActivityType = "task"
	StartMilestone  ActivityType = "start_milestone"
	FinishMilestone ActivityType = "finish_milestone"
	LevelOfEffort   ActivityType = "level_of_effort"
)

// ConstraintType enumerates the date constraints of SPEC section 6.
type ConstraintType string

const (
	SNET ConstraintType = "SNET" // start no earlier than
	SNLT ConstraintType = "SNLT" // start no later than
	FNET ConstraintType = "FNET" // finish no earlier than
	FNLT ConstraintType = "FNLT" // finish no later than
	MSO  ConstraintType = "MSO"  // mandatory start on
	MFO  ConstraintType = "MFO"  // mandatory finish on
	ALAP ConstraintType = "ALAP" // as late as possible
)

// Valid reports whether c is a known constraint type.
func (c ConstraintType) Valid() bool {
	switch c {
	case SNET, SNLT, FNET, FNLT, MSO, MFO, ALAP:
		return true
	}
	return false
}

// NeedsDate reports whether the constraint carries a date.
func (c ConstraintType) NeedsDate() bool { return c != ALAP }

// Constraint is an optional date constraint on an activity.
type Constraint struct {
	Type ConstraintType
	Date time.Time // zero for ALAP
}

// Progress records actuals for a started or finished activity.
type Progress struct {
	ActualStart  time.Time // zero when not started
	ActualFinish time.Time // zero when not finished
	Remaining    int       // remaining duration in working minutes
}

// Started reports whether the activity has an actual start.
func (p *Progress) Started() bool { return p != nil && !p.ActualStart.IsZero() }

// Finished reports whether the activity has an actual finish.
func (p *Progress) Finished() bool { return p != nil && !p.ActualFinish.IsZero() }

// Assignment links an activity to a resource for the activity's duration.
type Assignment struct {
	Resource string
	Units    float64 // units required per working minute, e.g. 1.0 or 0.5
}

// Activity is one schedulable unit of work.
type Activity struct {
	ID         string
	Name       string
	Type       ActivityType
	Duration   int    // original duration in working minutes
	Calendar   string // calendar ID; empty means the project default
	WBS        string
	Priority   int // levelling priority; lower numbers level first, 0 = unset
	Constraint *Constraint
	Progress   *Progress
	Resources  []Assignment
}

// IsMilestone reports whether the activity is a zero-duration milestone.
func (a *Activity) IsMilestone() bool {
	return a.Type == StartMilestone || a.Type == FinishMilestone
}

// Relationship is a logic link from Pred to Succ.
type Relationship struct {
	Pred        string
	Succ        string
	Type        RelType
	Lag         int    // working minutes; may be negative (a lead)
	LagCalendar string // optional override; see SPEC 5.4
}

// Interval is a span of working time within one day, in minutes after midnight.
// Start is inclusive and End exclusive; End may be 1440.
type Interval struct {
	Start int
	End   int
}

// Minutes returns the working minutes in the interval.
func (iv Interval) Minutes() int { return iv.End - iv.Start }

// Exception overrides the weekly pattern for one date. An empty Work slice
// makes the day non-working.
type Exception struct {
	Date time.Time
	Work []Interval
}

// CalendarDef is the declarative form of a work calendar.
type CalendarDef struct {
	ID         string
	Name       string
	Week       [7][]Interval // indexed by time.Weekday (Sunday = 0)
	Exceptions []Exception
}

// Resource is a renewable resource with a constant availability limit.
type Resource struct {
	ID       string
	Name     string
	MaxUnits float64
	Calendar string
}

// LagCalendarRule selects the calendar used to measure lags (SPEC 5.4).
type LagCalendarRule string

const (
	LagPredecessor LagCalendarRule = "predecessor"
	LagSuccessor   LagCalendarRule = "successor"
	Lag24Hour      LagCalendarRule = "24h"
	LagProject     LagCalendarRule = "project"
)

// ProgressLogic selects out-of-sequence handling (SPEC 8.3).
type ProgressLogic string

const (
	RetainedLogic    ProgressLogic = "retained"
	ProgressOverride ProgressLogic = "override"
)

// Settings are project-wide scheduling options.
type Settings struct {
	LagCalendar      LagCalendarRule
	ProgressLogic    ProgressLogic
	LevelWithinFloat bool
	Level            bool
}

// Project is the root of the model.
type Project struct {
	Name            string
	Start           time.Time
	DataDate        time.Time // zero when the project has no progress
	DefaultCalendar string
	Calendars       []CalendarDef
	Activities      []Activity
	Relationships   []Relationship
	Resources       []Resource
	Settings        Settings
}

// ActivityIndex maps activity IDs to positions in p.Activities.
func (p *Project) ActivityIndex() map[string]int {
	idx := make(map[string]int, len(p.Activities))
	for i := range p.Activities {
		idx[p.Activities[i].ID] = i
	}
	return idx
}

// CalendarByID returns the calendar definition with the given ID.
func (p *Project) CalendarByID(id string) (*CalendarDef, bool) {
	for i := range p.Calendars {
		if p.Calendars[i].ID == id {
			return &p.Calendars[i], true
		}
	}
	return nil, false
}

// CalendarOf returns the calendar ID that governs activity a.
func (p *Project) CalendarOf(a *Activity) string {
	if a.Calendar != "" {
		return a.Calendar
	}
	return p.DefaultCalendar
}

// ValidationError lists every problem found by Validate.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	if len(e.Problems) == 1 {
		return "invalid project: " + e.Problems[0]
	}
	return fmt.Sprintf("invalid project: %d problems, first: %s", len(e.Problems), e.Problems[0])
}
