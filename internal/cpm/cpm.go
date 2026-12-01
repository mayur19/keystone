// Package cpm computes early and late dates, total float and free float with
// the critical path method (SPEC section 5).
//
// Current scope: finish-to-start links with lags, a single weekly calendar,
// no constraints and no progress. Everything else returns a
// NotImplementedError naming the task that will add it.
package cpm

import (
	"fmt"
	"time"

	"keystone/internal/calendar"
	"keystone/internal/errs"
	"keystone/internal/model"
)

// Dates holds the computed schedule for one activity.
type Dates struct {
	ES, EF time.Time // early start and finish
	LS, LF time.Time // late start and finish
	// Start and Finish are the scheduled dates. They equal ES/EF unless the
	// activity is ALAP, levelled or in progress.
	Start, Finish time.Time
	TotalFloat    int // working minutes on the activity calendar
	FreeFloat     int // working minutes on the activity calendar
	Critical      bool
}

// Result is the output of Schedule.
type Result struct {
	Start    time.Time
	Finish   time.Time
	Order    []int   // topological order used for the passes
	Dates    []Dates // indexed like Project.Activities
	Warnings []string
}

// Options tune a scheduling run.
type Options struct {
	// CriticalThreshold marks activities with total float <= threshold
	// (working minutes) as critical. Zero means "float <= 0".
	CriticalThreshold int
}

type link struct {
	other int
	rel   *model.Relationship
}

// Schedule runs the forward and backward passes over p.
func Schedule(p *model.Project, opt Options) (*Result, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := checkSupported(p); err != nil {
		return nil, err
	}
	def, _ := p.CalendarByID(p.DefaultCalendar)
	cal, err := calendar.Compile(*def)
	if err != nil {
		return nil, err
	}
	order, err := p.TopoOrder()
	if err != nil {
		return nil, err
	}

	n := len(p.Activities)
	idx := p.ActivityIndex()
	preds := make([][]link, n)
	succs := make([][]link, n)
	for i := range p.Relationships {
		r := &p.Relationships[i]
		pi, si := idx[r.Pred], idx[r.Succ]
		preds[si] = append(preds[si], link{pi, r})
		succs[pi] = append(succs[pi], link{si, r})
	}

	res := &Result{Order: order, Dates: make([]Dates, n)}
	d := res.Dates
	projStart, err := cal.NextWorkStart(p.Start)
	if err != nil {
		return nil, err
	}
	res.Start = projStart

	// Forward pass.
	for _, i := range order {
		a := &p.Activities[i]
		var es time.Time
		driven := false
		for _, l := range preds[i] {
			cand, err := fsSuccessorStart(cal, d[l.other].EF, l.rel.Lag)
			if err != nil {
				return nil, err
			}
			if !driven || cand.After(es) {
				es = cand
				driven = true
			}
		}
		if !driven || es.Before(projStart) {
			es = projStart
		}
		// A finish milestone (or any zero-duration task) sits on the instant
		// its predecessors finish; everything else starts at a working start.
		if a.Duration > 0 || !driven || a.Type == model.StartMilestone {
			if es, err = cal.NextWorkStart(es); err != nil {
				return nil, err
			}
		}
		ef, err := cal.Add(es, a.Duration)
		if err != nil {
			return nil, err
		}
		d[i].ES, d[i].EF = es, ef
		if ef.After(res.Finish) {
			res.Finish = ef
		}
	}

	// Backward pass.
	for k := len(order) - 1; k >= 0; k-- {
		i := order[k]
		a := &p.Activities[i]
		lf := res.Finish
		drivenBack := false
		for _, l := range succs[i] {
			cand, err := fsPredecessorFinish(cal, d[l.other].LS, l.rel.Lag)
			if err != nil {
				return nil, err
			}
			if cand.Before(lf) {
				lf = cand
				drivenBack = true
			}
		}
		// Mirror of the forward rule: a start milestone sits on the instant
		// its successors start; everything else ends at a working finish.
		if !(a.Type == model.StartMilestone && drivenBack) {
			if lf, err = cal.PrevWorkEnd(lf); err != nil {
				return nil, err
			}
		}
		ls, err := cal.Sub(lf, a.Duration)
		if err != nil {
			return nil, err
		}
		d[i].LS, d[i].LF = ls, lf
	}

	// Floats.
	for i := range p.Activities {
		di := &d[i]
		di.Start, di.Finish = di.ES, di.EF
		di.TotalFloat = cal.WorkBetween(di.ES, di.LS)
		ff := cal.WorkBetween(di.EF, res.Finish)
		for _, l := range succs[i] {
			ref := di.EF
			if l.rel.Lag != 0 {
				if ref, err = cal.Add(di.EF, l.rel.Lag); err != nil {
					return nil, err
				}
			}
			if f := cal.WorkBetween(ref, d[l.other].ES); f < ff {
				ff = f
			}
		}
		di.FreeFloat = ff
		di.Critical = di.TotalFloat <= opt.CriticalThreshold
	}
	return res, nil
}

// fsSuccessorStart returns the earliest start a finish-to-start link allows,
// before start-type normalisation.
func fsSuccessorStart(cal *calendar.Calendar, predEF time.Time, lag int) (time.Time, error) {
	if lag == 0 {
		return predEF, nil
	}
	return cal.Add(predEF, lag)
}

// fsPredecessorFinish returns the latest finish a finish-to-start link
// allows, before finish-type normalisation.
func fsPredecessorFinish(cal *calendar.Calendar, succLS time.Time, lag int) (time.Time, error) {
	if lag == 0 {
		return succLS, nil
	}
	return cal.Sub(succLS, lag)
}

// checkSupported rejects inputs that need features not built yet.
func checkSupported(p *model.Project) error {
	if len(p.Calendars) > 1 {
		return errs.NotImplemented("KS-030", "multiple calendars")
	}
	for i := range p.Activities {
		a := &p.Activities[i]
		if a.Calendar != "" && a.Calendar != p.DefaultCalendar {
			return errs.NotImplemented("KS-030", "activity calendars")
		}
		if a.Constraint != nil {
			return errs.NotImplemented(constraintTask(a.Constraint.Type), fmt.Sprintf("%s constraint", a.Constraint.Type))
		}
		if a.Progress != nil {
			return errs.NotImplemented("KS-050", "progress and actual dates")
		}
		if a.Type == model.LevelOfEffort {
			return errs.NotImplemented("KS-027", "level-of-effort activities")
		}
	}
	if !p.DataDate.IsZero() {
		return errs.NotImplemented("KS-050", "data date")
	}
	for _, r := range p.Relationships {
		switch r.Type {
		case model.SS:
			return errs.NotImplemented("KS-020", "start-to-start relationships")
		case model.FF:
			return errs.NotImplemented("KS-021", "finish-to-finish relationships")
		case model.SF:
			return errs.NotImplemented("KS-022", "start-to-finish relationships")
		}
		if r.LagCalendar != "" {
			return errs.NotImplemented("KS-033", "per-relationship lag calendars")
		}
	}
	if p.Settings.Level {
		return errs.NotImplemented("KS-061", "resource levelling")
	}
	return nil
}

func constraintTask(t model.ConstraintType) string {
	switch t {
	case model.SNET:
		return "KS-040"
	case model.FNET:
		return "KS-041"
	case model.SNLT:
		return "KS-042"
	case model.FNLT:
		return "KS-043"
	case model.MSO:
		return "KS-044"
	case model.MFO:
		return "KS-045"
	case model.ALAP:
		return "KS-046"
	}
	return "KS-040"
}
