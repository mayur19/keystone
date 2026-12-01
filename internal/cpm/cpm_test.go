package cpm

import (
	"errors"
	"testing"
	"time"

	"keystone/internal/calendar"
	"keystone/internal/errs"
	"keystone/internal/gen"
	"keystone/internal/model"
)

func tm(s string) time.Time {
	t, err := time.Parse(model.TimeLayout, s)
	if err != nil {
		panic(err)
	}
	return t
}

func base(acts []model.Activity, rels []model.Relationship) *model.Project {
	return &model.Project{
		Name: "t", Start: tm("2027-01-04T00:00"), DefaultCalendar: "STD",
		Calendars:     []model.CalendarDef{calendar.Standard("STD")},
		Activities:    acts,
		Relationships: rels,
	}
}

func day(n int) int { return n * 8 * 60 }

func TestChain(t *testing.T) {
	p := base(
		[]model.Activity{{ID: "A", Duration: day(5)}, {ID: "B", Duration: day(3)}},
		[]model.Relationship{{Pred: "A", Succ: "B", Type: model.FS}},
	)
	res, err := Schedule(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Dates[1].EF; !got.Equal(tm("2027-01-13T17:00")) {
		t.Fatalf("B.EF = %v", got)
	}
	if !res.Finish.Equal(tm("2027-01-13T17:00")) {
		t.Fatalf("finish = %v", res.Finish)
	}
	for i, d := range res.Dates {
		if !d.Critical || d.TotalFloat != 0 {
			t.Errorf("activity %d should be critical with zero float: %+v", i, d)
		}
	}
}

func TestCycleRejected(t *testing.T) {
	p := base(
		[]model.Activity{{ID: "A", Duration: 60}, {ID: "B", Duration: 60}},
		[]model.Relationship{{Pred: "A", Succ: "B", Type: model.FS}, {Pred: "B", Succ: "A", Type: model.FS}},
	)
	if _, err := Schedule(p, Options{}); err == nil {
		t.Fatal("cycle accepted")
	}
}

func TestUnsupportedFeatures(t *testing.T) {
	cases := []struct {
		task string
		edit func(p *model.Project)
	}{
		{"KS-020", func(p *model.Project) { p.Relationships[0].Type = model.SS }},
		{"KS-021", func(p *model.Project) { p.Relationships[0].Type = model.FF }},
		{"KS-022", func(p *model.Project) { p.Relationships[0].Type = model.SF }},
		{"KS-040", func(p *model.Project) {
			p.Activities[1].Constraint = &model.Constraint{Type: model.SNET, Date: tm("2027-02-01T08:00")}
		}},
		{"KS-050", func(p *model.Project) { p.DataDate = tm("2027-01-06T08:00") }},
		{"KS-061", func(p *model.Project) { p.Settings.Level = true }},
	}
	for _, tc := range cases {
		p := base(
			[]model.Activity{{ID: "A", Duration: day(1)}, {ID: "B", Duration: day(1)}},
			[]model.Relationship{{Pred: "A", Succ: "B", Type: model.FS}},
		)
		tc.edit(p)
		_, err := Schedule(p, Options{})
		if !errors.Is(err, errs.ErrNotImplemented) || errs.TaskOf(err) != tc.task {
			t.Errorf("want %s not implemented, got %v", tc.task, err)
		}
	}
}

func TestGeneratedFSOnly(t *testing.T) {
	o := gen.Defaults(10000, 11)
	o.FSOnly = true
	p := gen.Generate(o)
	res, err := Schedule(p, Options{})
	if err != nil {
		t.Fatal(err)
	}
	// Basic invariants that must hold for any schedule without constraints.
	idx := p.ActivityIndex()
	for i, d := range res.Dates {
		if d.TotalFloat < 0 {
			t.Fatalf("%s: negative float %d without constraints", p.Activities[i].ID, d.TotalFloat)
		}
		if d.FreeFloat > d.TotalFloat {
			t.Fatalf("%s: free float %d exceeds total float %d", p.Activities[i].ID, d.FreeFloat, d.TotalFloat)
		}
		if d.LS.Before(d.ES) {
			t.Fatalf("%s: late start before early start", p.Activities[i].ID)
		}
	}
	for _, r := range p.Relationships {
		if r.Lag == 0 && res.Dates[idx[r.Succ]].ES.Before(res.Dates[idx[r.Pred]].EF) {
			t.Fatalf("%s->%s: successor starts before predecessor finishes", r.Pred, r.Succ)
		}
	}
	crit := 0
	for _, d := range res.Dates {
		if d.Critical {
			crit++
		}
	}
	if crit == 0 {
		t.Fatal("no critical path found")
	}
}

func BenchmarkSchedule10k(b *testing.B) {
	o := gen.Defaults(10000, 1)
	o.FSOnly = true
	p := gen.Generate(o)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Schedule(p, Options{}); err != nil {
			b.Fatal(err)
		}
	}
}
