package projfile

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"keystone/internal/gen"
)

func TestRoundTrip(t *testing.T) {
	p := gen.Generate(gen.Defaults(500, 5))
	var buf bytes.Buffer
	if err := Write(&buf, p); err != nil {
		t.Fatal(err)
	}
	q, err := Read(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p, q) {
		t.Fatal("project changed after a write/read round trip")
	}
	var again bytes.Buffer
	if err := Write(&again, q); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), again.Bytes()) {
		t.Fatal("encoding is not stable")
	}
}

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	p := gen.Generate(gen.Defaults(50, 1))
	if err := Save(path, p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatal("temporary file left behind")
	}
	q, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(q.Activities) != 50 {
		t.Fatalf("loaded %d activities", len(q.Activities))
	}
}

func TestRejectsBadInput(t *testing.T) {
	cases := map[string]string{
		"wrong format":    `{"format":"other","version":1}`,
		"wrong version":   `{"format":"keystone-project","version":9}`,
		"unknown field":   `{"format":"keystone-project","version":1,"bogus":1}`,
		"bad start":       `{"format":"keystone-project","version":1,"start":"tomorrow"}`,
		"bad weekday":     `{"format":"keystone-project","version":1,"start":"2027-01-04T00:00","calendars":[{"id":"C","week":{"funday":[]}}]}`,
		"bad clock":       `{"format":"keystone-project","version":1,"start":"2027-01-04T00:00","calendars":[{"id":"C","week":{"mon":[["8am","12:00"]]}}]}`,
		"bad type":        `{"format":"keystone-project","version":1,"start":"2027-01-04T00:00","activities":[{"id":"A","duration_h":1,"type":"epic"}]}`,
		"bad lag setting": `{"format":"keystone-project","version":1,"start":"2027-01-04T00:00","settings":{"lag_calendar":"moon"}}`,
	}
	for name, doc := range cases {
		if _, err := Read(strings.NewReader(doc)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
