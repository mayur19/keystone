package model

import "fmt"

// Validate checks structural integrity: unique IDs, known references,
// sane durations and an acyclic relationship graph. It does not check
// anything that requires scheduling.
func (p *Project) Validate() error {
	var probs []string
	add := func(format string, args ...any) { probs = append(probs, fmt.Sprintf(format, args...)) }

	if p.Start.IsZero() {
		add("project start is missing")
	}
	cals := map[string]bool{}
	for _, c := range p.Calendars {
		if c.ID == "" {
			add("calendar with empty id")
			continue
		}
		if cals[c.ID] {
			add("duplicate calendar id %q", c.ID)
		}
		cals[c.ID] = true
		total := 0
		for wd, ivs := range c.Week {
			prevEnd := -1
			for _, iv := range ivs {
				if iv.Start < 0 || iv.End > 1440 || iv.Start >= iv.End {
					add("calendar %q weekday %d: bad interval %d-%d", c.ID, wd, iv.Start, iv.End)
				}
				if iv.Start < prevEnd {
					add("calendar %q weekday %d: intervals overlap or are unsorted", c.ID, wd)
				}
				prevEnd = iv.End
				total += iv.Minutes()
			}
		}
		if total == 0 {
			add("calendar %q has no working time in its weekly pattern", c.ID)
		}
	}
	if !cals[p.DefaultCalendar] {
		add("default calendar %q is not defined", p.DefaultCalendar)
	}

	res := map[string]bool{}
	for _, r := range p.Resources {
		if res[r.ID] {
			add("duplicate resource id %q", r.ID)
		}
		res[r.ID] = true
		if r.MaxUnits <= 0 {
			add("resource %q: max units must be positive", r.ID)
		}
	}

	ids := map[string]bool{}
	for i := range p.Activities {
		a := &p.Activities[i]
		if a.ID == "" {
			add("activity at position %d has an empty id", i)
			continue
		}
		if ids[a.ID] {
			add("duplicate activity id %q", a.ID)
		}
		ids[a.ID] = true
		if a.Duration < 0 {
			add("activity %q: negative duration", a.ID)
		}
		if a.IsMilestone() && a.Duration != 0 {
			add("activity %q: milestones must have zero duration", a.ID)
		}
		if a.Calendar != "" && !cals[a.Calendar] {
			add("activity %q: unknown calendar %q", a.ID, a.Calendar)
		}
		if c := a.Constraint; c != nil {
			if !c.Type.Valid() {
				add("activity %q: unknown constraint %q", a.ID, c.Type)
			} else if c.Type.NeedsDate() && c.Date.IsZero() {
				add("activity %q: constraint %s needs a date", a.ID, c.Type)
			}
		}
		for _, as := range a.Resources {
			if !res[as.Resource] {
				add("activity %q: unknown resource %q", a.ID, as.Resource)
			}
			if as.Units <= 0 {
				add("activity %q: assignment units must be positive", a.ID)
			}
		}
	}

	seen := map[[2]string]bool{}
	for _, r := range p.Relationships {
		if !ids[r.Pred] {
			add("relationship %s->%s: unknown predecessor", r.Pred, r.Succ)
		}
		if !ids[r.Succ] {
			add("relationship %s->%s: unknown successor", r.Pred, r.Succ)
		}
		if r.Pred == r.Succ {
			add("relationship %s->%s: self link", r.Pred, r.Succ)
		}
		if !r.Type.Valid() {
			add("relationship %s->%s: unknown type %q", r.Pred, r.Succ, r.Type)
		}
		k := [2]string{r.Pred, r.Succ}
		if seen[k] {
			add("relationship %s->%s: duplicate link", r.Pred, r.Succ)
		}
		seen[k] = true
	}

	if len(probs) == 0 {
		if _, err := p.TopoOrder(); err != nil {
			add("%v", err)
		}
	}
	if len(probs) > 0 {
		return &ValidationError{Problems: probs}
	}
	return nil
}

// TopoOrder returns activity indices in a topological order of the
// relationship graph (Kahn's algorithm, ties broken by file order so the
// result is deterministic). It fails if the graph has a cycle.
func (p *Project) TopoOrder() ([]int, error) {
	idx := p.ActivityIndex()
	n := len(p.Activities)
	indeg := make([]int, n)
	succ := make([][]int, n)
	for _, r := range p.Relationships {
		pi, ok1 := idx[r.Pred]
		si, ok2 := idx[r.Succ]
		if !ok1 || !ok2 {
			continue
		}
		succ[pi] = append(succ[pi], si)
		indeg[si]++
	}
	queue := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
	}
	order := make([]int, 0, n)
	for head := 0; head < len(queue); head++ {
		v := queue[head]
		order = append(order, v)
		for _, s := range succ[v] {
			indeg[s]--
			if indeg[s] == 0 {
				queue = append(queue, s)
			}
		}
	}
	if len(order) != n {
		for i := 0; i < n; i++ {
			if indeg[i] > 0 {
				return nil, fmt.Errorf("relationship cycle involving activity %q", p.Activities[i].ID)
			}
		}
	}
	return order, nil
}
