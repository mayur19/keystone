package gen

import (
	"bytes"
	"crypto/sha256"
	"testing"

	"keystone/internal/projfile"
)

func encode(t *testing.T, o Options) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := projfile.Write(&buf, Generate(o)); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDeterministic(t *testing.T) {
	o := Defaults(2000, 7)
	a := sha256.Sum256(encode(t, o))
	b := sha256.Sum256(encode(t, o))
	if a != b {
		t.Fatal("same seed produced different output")
	}
	o.Seed = 8
	if sha256.Sum256(encode(t, o)) == a {
		t.Fatal("different seeds produced identical output")
	}
}

func TestTenThousandIsValid(t *testing.T) {
	for _, fsOnly := range []bool{true, false} {
		o := Defaults(10000, 42)
		o.FSOnly = fsOnly
		p := Generate(o)
		if len(p.Activities) != 10000 {
			t.Fatalf("got %d activities", len(p.Activities))
		}
		if len(p.Relationships) < 10000 {
			t.Fatalf("suspiciously few relationships: %d", len(p.Relationships))
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("fsOnly=%v: %v", fsOnly, err)
		}
	}
}

func TestSingleOpenEnd(t *testing.T) {
	p := Generate(Defaults(3000, 3))
	hasSucc := map[string]bool{}
	for _, r := range p.Relationships {
		hasSucc[r.Pred] = true
	}
	open := 0
	for _, a := range p.Activities {
		if !hasSucc[a.ID] {
			open++
		}
	}
	if open != 1 {
		t.Fatalf("want exactly one activity without successors, got %d", open)
	}
}
