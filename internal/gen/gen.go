// Package gen builds large, realistic-looking synthetic schedules for
// performance work and stress tests. Output depends only on the Options, so
// the same seed always produces byte-identical project files.
package gen

import (
	"fmt"
	"math/rand"
	"time"

	"keystone/internal/calendar"
	"keystone/internal/model"
)

// Options control the shape of a generated schedule.
type Options struct {
	Seed       int64
	Activities int // number of activities, including milestones
	// FSOnly restricts the generator to finish-to-start links on a single
	// calendar with no constraints, resources or progress. Such schedules
	// can be handled by the current engine.
	FSOnly bool
	// Window is how far back (in activity positions) a predecessor may be.
	// Small windows give long chains; large windows give wide networks.
	Window    int
	Resources int     // number of resources when !FSOnly
	MaxPreds  int     // upper bound on predecessors per activity
	LagRatio  float64 // share of links that carry a non-zero lag
}

// Defaults returns sensible options for n activities.
func Defaults(n int, seed int64) Options {
	return Options{Seed: seed, Activities: n, Window: 300, Resources: 40, MaxPreds: 3, LagRatio: 0.1}
}

// Start is the fixed project start used by generated schedules.
var Start = time.Date(2027, time.January, 4, 0, 0, 0, 0, time.UTC)

// Generate builds the schedule described by opt.
func Generate(opt Options) *model.Project {
	if opt.Window <= 0 {
		opt.Window = 300
	}
	if opt.MaxPreds <= 0 {
		opt.MaxPreds = 3
	}
	rng := rand.New(rand.NewSource(opt.Seed))
	p := &model.Project{
		Name:            fmt.Sprintf("Generated schedule (%d activities, seed %d)", opt.Activities, opt.Seed),
		Start:           Start,
		DefaultCalendar: "STD",
		Calendars:       []model.CalendarDef{calendar.Standard("STD")},
		Settings:        model.Settings{LagCalendar: model.LagPredecessor, ProgressLogic: model.RetainedLogic},
	}
	if !opt.FSOnly {
		p.Calendars = append(p.Calendars, fourTens(), roundTheClock())
		for r := 0; r < opt.Resources; r++ {
			p.Resources = append(p.Resources, model.Resource{
				ID: fmt.Sprintf("R%03d", r+1), Name: resourceName(r), MaxUnits: float64(1 + rng.Intn(4)),
			})
		}
	}

	areas := 1 + opt.Activities/500
	for i := 0; i < opt.Activities; i++ {
		area := i * areas / max(opt.Activities, 1)
		a := model.Activity{
			ID:   fmt.Sprintf("A%05d", i+1),
			Name: fmt.Sprintf("%s %d", verbs[rng.Intn(len(verbs))], i+1),
			Type: model.Task,
			WBS:  fmt.Sprintf("%d.%d", area+1, 1+(i%50)/10),
		}
		switch {
		case i == 0:
			a.Type = model.StartMilestone
		case i == opt.Activities-1:
			a.Type = model.FinishMilestone
		case rng.Intn(40) == 0:
			a.Type = model.FinishMilestone
		default:
			a.Duration = (1 + rng.Intn(15)) * 8 * 60
			if rng.Intn(6) == 0 {
				a.Duration = (2 + rng.Intn(30)) * 60 // hour-granular work
			}
		}
		if !opt.FSOnly && a.Duration > 0 {
			switch rng.Intn(10) {
			case 0:
				a.Calendar = "4X10"
			case 1:
				a.Calendar = "24H"
			}
			if rng.Intn(3) > 0 && len(p.Resources) > 0 {
				a.Resources = []model.Assignment{{
					Resource: p.Resources[rng.Intn(len(p.Resources))].ID,
					Units:    float64(1 + rng.Intn(2)),
				}}
			}
			if rng.Intn(60) == 0 {
				off := rng.Intn(200)
				a.Constraint = &model.Constraint{Type: model.SNET, Date: Start.AddDate(0, 0, off)}
			}
			a.Priority = rng.Intn(5)
		}
		p.Activities = append(p.Activities, a)
	}

	seen := map[[2]int]bool{}
	for i := 1; i < opt.Activities; i++ {
		np := 1 + rng.Intn(opt.MaxPreds)
		for k := 0; k < np; k++ {
			lo := i - opt.Window
			if lo < 0 {
				lo = 0
			}
			j := lo + rng.Intn(i-lo)
			if seen[[2]int{j, i}] {
				continue
			}
			seen[[2]int{j, i}] = true
			r := model.Relationship{Pred: p.Activities[j].ID, Succ: p.Activities[i].ID, Type: model.FS}
			if !opt.FSOnly {
				switch x := rng.Intn(100); {
				case x < 10:
					r.Type = model.SS
				case x < 17:
					r.Type = model.FF
				case x < 19:
					r.Type = model.SF
				}
			}
			if rng.Float64() < opt.LagRatio {
				r.Lag = (rng.Intn(9) - 2) * 8 * 60 // leads of up to two days, lags up to six
			}
			p.Relationships = append(p.Relationships, r)
		}
	}
	// Tie every open end to the finish milestone so the network has a
	// single finish, as a real schedule should.
	hasSucc := make([]bool, opt.Activities)
	for _, r := range p.Relationships {
		var i int
		fmt.Sscanf(r.Pred, "A%05d", &i)
		hasSucc[i-1] = true
	}
	last := opt.Activities - 1
	for i := 0; i < last; i++ {
		if !hasSucc[i] {
			p.Relationships = append(p.Relationships, model.Relationship{
				Pred: p.Activities[i].ID, Succ: p.Activities[last].ID, Type: model.FS,
			})
		}
	}
	return p
}

func fourTens() model.CalendarDef {
	d := model.CalendarDef{ID: "4X10", Name: "Four tens"}
	day := []model.Interval{{Start: 7 * 60, End: 12 * 60}, {Start: 12*60 + 30, End: 17*60 + 30}}
	for wd := time.Monday; wd <= time.Thursday; wd++ {
		d.Week[wd] = day
	}
	return d
}

func roundTheClock() model.CalendarDef {
	d := model.CalendarDef{ID: "24H", Name: "Continuous"}
	for wd := 0; wd < 7; wd++ {
		d.Week[wd] = []model.Interval{{Start: 0, End: 1440}}
	}
	return d
}

var verbs = []string{
	"Excavate", "Pour", "Frame", "Inspect", "Install", "Commission", "Test", "Survey", "Design",
	"Review", "Procure", "Fabricate", "Deliver", "Erect", "Wire", "Pipe", "Insulate", "Paint",
	"Clad", "Grade", "Backfill", "Approve", "Submit", "Calibrate", "Flush", "Energise",
}

var trades = []string{"Crew", "Crane", "Electricians", "Fitters", "Welders", "Surveyors", "Inspectors", "Painters"}

func resourceName(i int) string {
	return fmt.Sprintf("%s %d", trades[i%len(trades)], i/len(trades)+1)
}
