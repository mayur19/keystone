// Package server exposes a project over HTTP and serves the web client
// (SPEC section 11).
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"keystone/internal/cpm"
	"keystone/internal/errs"
	"keystone/internal/model"
	"keystone/internal/projfile"
)

// Server holds one open project. All handlers are safe for concurrent use.
type Server struct {
	mu      sync.RWMutex
	project *model.Project
	webDir  string
	mux     *http.ServeMux
}

// New returns a server for p that serves static files from webDir.
// An empty webDir disables the static file handler.
func New(p *model.Project, webDir string) *Server {
	s := &Server{project: p, webDir: webDir, mux: http.NewServeMux()}
	s.mux.HandleFunc("/api/health", s.health)
	s.mux.HandleFunc("/api/project", s.getProject)
	s.mux.HandleFunc("/api/schedule", s.getSchedule)
	s.mux.HandleFunc("/api/activities/", s.notImplemented("KS-110", "activity editing"))
	s.mux.HandleFunc("/api/relationships/", s.notImplemented("KS-110", "relationship editing"))
	s.mux.HandleFunc("/api/undo", s.notImplemented("KS-103", "undo"))
	s.mux.HandleFunc("/api/redo", s.notImplemented("KS-103", "redo"))
	s.mux.HandleFunc("/api/level", s.notImplemented("KS-061", "resource levelling"))
	s.mux.HandleFunc("/api/import/xer", s.notImplemented("KS-080", "XER import"))
	s.mux.HandleFunc("/api/import/mspdi", s.notImplemented("KS-085", "project XML import"))
	if webDir != "" {
		s.mux.Handle("/", http.FileServer(http.Dir(webDir)))
	}
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	s.mux.ServeHTTP(w, r)
	if r.URL.Path != "/api/health" {
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Microsecond))
	}
}

type apiError struct {
	Error string `json:"error"`
	Task  string `json:"task,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errs.ErrNotImplemented):
		writeJSON(w, http.StatusNotImplemented, apiError{Error: err.Error(), Task: errs.TaskOf(err)})
	default:
		var ve *model.ValidationError
		if errors.As(err, &ve) {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "invalid project", "problems": ve.Problems})
			return
		}
		log.Printf("internal error: %v", err)
		writeJSON(w, http.StatusInternalServerError, apiError{Error: "internal error"})
	}
}

func onlyGET(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, apiError{Error: "method not allowed"})
		return false
	}
	return true
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	s.mu.RLock()
	f := projfile.FromModel(s.project)
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, f)
}

// ScheduleRow is one activity in the /api/schedule response.
type ScheduleRow struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	WBS      string  `json:"wbs,omitempty"`
	ES       string  `json:"es"`
	EF       string  `json:"ef"`
	LS       string  `json:"ls"`
	LF       string  `json:"lf"`
	Start    string  `json:"start"`
	Finish   string  `json:"finish"`
	TFH      float64 `json:"tf_h"`
	FFH      float64 `json:"ff_h"`
	Critical bool    `json:"critical"`
}

// ScheduleResponse is the body of GET /api/schedule.
type ScheduleResponse struct {
	Start      string        `json:"start"`
	Finish     string        `json:"finish"`
	ComputedMS float64       `json:"computed_ms"`
	Rows       []ScheduleRow `json:"rows"`
}

func (s *Server) getSchedule(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	t0 := time.Now()
	res, err := cpm.Schedule(s.project, cpm.Options{})
	if err != nil {
		writeErr(w, err)
		return
	}
	out := ScheduleResponse{
		Start: res.Start.Format(model.TimeLayout), Finish: res.Finish.Format(model.TimeLayout),
		ComputedMS: float64(time.Since(t0).Microseconds()) / 1000,
		Rows:       make([]ScheduleRow, len(res.Dates)),
	}
	for i, d := range res.Dates {
		a := &s.project.Activities[i]
		out.Rows[i] = ScheduleRow{
			ID: a.ID, Name: a.Name, WBS: a.WBS,
			ES: d.ES.Format(model.TimeLayout), EF: d.EF.Format(model.TimeLayout),
			LS: d.LS.Format(model.TimeLayout), LF: d.LF.Format(model.TimeLayout),
			Start: d.Start.Format(model.TimeLayout), Finish: d.Finish.Format(model.TimeLayout),
			TFH: float64(d.TotalFloat) / 60, FFH: float64(d.FreeFloat) / 60, Critical: d.Critical,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) notImplemented(task, feature string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, errs.NotImplemented(task, feature))
	}
}
