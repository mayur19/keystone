// Package level resolves resource over-allocation by delaying activities
// (SPEC section 9). It runs after the CPM passes and only ever moves
// scheduled dates later; early and late dates are left untouched.
package level

import (
	"keystone/internal/cpm"
	"keystone/internal/errs"
	"keystone/internal/model"
)

// Rule names the ordering used to pick the next activity to place.
type Rule string

const (
	ByEarlyStart  Rule = "es"
	ByTotalFloat  Rule = "tf"
	ByPriority    Rule = "priority"
	ByActivityID  Rule = "id"
	ByLateStart   Rule = "ls"
	ByDuration    Rule = "duration"
	ByResourceUse Rule = "resource_use"
)

// DefaultRules is the tie-break chain of SPEC 9.3: activity priority, then
// early start, then total float, then activity ID.
var DefaultRules = []Rule{ByPriority, ByEarlyStart, ByTotalFloat, ByActivityID}

// Options tune a levelling run.
type Options struct {
	Rules       []Rule
	WithinFloat bool // never delay an activity beyond its late start
	AllowSplit  bool // allow splitting activities around peaks (SPEC 9.6)
}

// Usage is one entry of a resource profile.
type Usage struct {
	Resource string
	Units    float64
}

// Level delays activities in res so that no resource exceeds its limit.
// It updates Start/Finish in res.Dates and returns any unresolved
// over-allocations as warnings.
func Level(p *model.Project, res *cpm.Result, opt Options) error {
	if opt.AllowSplit {
		return errs.NotImplemented("KS-066", "levelling with activity splitting")
	}
	if opt.WithinFloat {
		return errs.NotImplemented("KS-064", "levelling within float")
	}
	return errs.NotImplemented("KS-061", "serial resource levelling")
}

// Profile returns, for each resource, the usage over time implied by the
// scheduled dates in res. It is the input to histograms and to Level.
func Profile(p *model.Project, res *cpm.Result) (map[string][]Usage, error) {
	return nil, errs.NotImplemented("KS-062", "resource usage profiles")
}
