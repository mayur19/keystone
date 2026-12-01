package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"keystone/internal/gen"
)

func newTestServer(t *testing.T, fsOnly bool) *httptest.Server {
	t.Helper()
	o := gen.Defaults(200, 9)
	o.FSOnly = fsOnly
	ts := httptest.NewServer(New(gen.Generate(o), ""))
	t.Cleanup(ts.Close)
	return ts
}

func TestScheduleEndpoint(t *testing.T) {
	ts := newTestServer(t, true)
	resp, err := http.Get(ts.URL + "/api/schedule")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var body ScheduleResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Rows) != 200 || body.Finish == "" {
		t.Fatalf("unexpected body: %d rows, finish %q", len(body.Rows), body.Finish)
	}
}

func TestUnsupportedScheduleIs501(t *testing.T) {
	ts := newTestServer(t, false) // mixed relationship types and calendars
	resp, err := http.Get(ts.URL + "/api/schedule")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotImplemented {
		t.Fatalf("status %d, want 501", resp.StatusCode)
	}
	var e apiError
	json.NewDecoder(resp.Body).Decode(&e)
	if e.Task == "" {
		t.Fatal("501 response should name the task")
	}
}

func TestProjectAndMethods(t *testing.T) {
	ts := newTestServer(t, true)
	resp, err := http.Get(ts.URL + "/api/project")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("project status %d", resp.StatusCode)
	}
	resp, err = http.Post(ts.URL+"/api/schedule", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("POST schedule status %d", resp.StatusCode)
	}
}
