package model

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func valid() *Project {
	var c CalendarDef
	c.ID = "STD"
	c.Week[time.Monday] = []Interval{{Start: 480, End: 1020}}
	return &Project{
		Start:           time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC),
		DefaultCalendar: "STD",
		Calendars:       []CalendarDef{c},
		Resources:       []Resource{{ID: "R", MaxUnits: 1}},
		Activities:      []Activity{{ID: "A", Duration: 60}, {ID: "B", Duration: 60}, {ID: "C", Duration: 60}},
		Relationships:   []Relationship{{Pred: "A", Succ: "B", Type: FS}, {Pred: "B", Succ: "C", Type: FS}},
	}
}

func TestValidProject(t *testing.T) {
	if err := valid().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidationProblems(t *testing.T) {
	cases := []struct {
		want string
		edit func(p *Project)
	}{
		{"duplicate activity", func(p *Project) { p.Activities[1].ID = "A" }},
		{"unknown predecessor", func(p *Project) { p.Relationships[0].Pred = "Z" }},
		{"self link", func(p *Project) { p.Relationships[0].Succ = "A" }},
		{"cycle", func(p *Project) {
			p.Relationships = append(p.Relationships, Relationship{Pred: "C", Succ: "A", Type: FS})
		}},
		{"unknown type", func(p *Project) { p.Relationships[0].Type = "XX" }},
		{"negative duration", func(p *Project) { p.Activities[0].Duration = -1 }},
		{"milestones must have zero", func(p *Project) { p.Activities[0].Type = FinishMilestone }},
		{"unknown calendar", func(p *Project) { p.Activities[0].Calendar = "NOPE" }},
		{"needs a date", func(p *Project) { p.Activities[0].Constraint = &Constraint{Type: SNET} }},
		{"unknown resource", func(p *Project) { p.Activities[0].Resources = []Assignment{{Resource: "Q", Units: 1}} }},
		{"default calendar", func(p *Project) { p.DefaultCalendar = "X" }},
		{"overlap", func(p *Project) {
			p.Calendars[0].Week[time.Monday] = []Interval{{Start: 480, End: 720}, {Start: 700, End: 900}}
		}},
		{"duplicate link", func(p *Project) { p.Relationships = append(p.Relationships, p.Relationships[0]) }},
	}
	for _, tc := range cases {
		p := valid()
		tc.edit(p)
		err := p.Validate()
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("%s: got %v", tc.want, err)
			continue
		}
		if !strings.Contains(strings.Join(ve.Problems, "|"), tc.want) {
			t.Errorf("%s: problems were %v", tc.want, ve.Problems)
		}
	}
}

func TestTopoOrderDeterministic(t *testing.T) {
	p := valid()
	p.Relationships = nil
	order, err := p.TopoOrder()
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range order {
		if v != i {
			t.Fatalf("unlinked activities should keep file order, got %v", order)
		}
	}
}
