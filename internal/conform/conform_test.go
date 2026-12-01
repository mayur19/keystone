package conform

import (
	"strings"
	"testing"
)

const refDir = "../../tests/reference"

// mustPass lists the reference schedules the current engine reproduces.
// Cases are only ever added here: once a case passes, losing it is a
// regression. Extend this list as tasks land.
var mustPass = []string{
	"R-001", "R-002", "R-003", "R-004", "R-005", "R-006",
	"R-007", "R-008", "R-009", "R-010", "R-011", "R-012",
}

func TestFixturesLoad(t *testing.T) {
	cases, err := LoadDir(refDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 40 {
		t.Fatalf("expected at least 40 reference schedules, found %d", len(cases))
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if seen[c.ID] {
			t.Errorf("duplicate case id %s", c.ID)
		}
		seen[c.ID] = true
		if len(c.Notes) == 0 {
			t.Errorf("%s: every case must explain its expected values in notes", c.ID)
		}
		if !strings.HasPrefix(c.ID, "R-") {
			t.Errorf("%s: case ids start with R-", c.ID)
		}
	}
}

func TestNoRegressions(t *testing.T) {
	cases, err := LoadDir(refDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]Case{}
	for _, c := range cases {
		byID[c.ID] = c
	}
	for _, id := range mustPass {
		c, ok := byID[id]
		if !ok {
			t.Errorf("%s: fixture missing", id)
			continue
		}
		if o := RunCase(c); o.Status != Pass {
			t.Errorf("%s regressed: %s %v %s", id, o.Status, o.Mismatches, o.Err)
		}
	}
}

func TestNothingErrors(t *testing.T) {
	cases, err := LoadDir(refDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if o := RunCase(c); o.Status == Error {
			t.Errorf("%s: unexpected error (fixtures must load and validate): %s", c.ID, o.Err)
		}
	}
}
