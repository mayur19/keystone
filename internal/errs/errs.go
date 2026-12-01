// Package errs defines the error values shared across Keystone packages.
package errs

import (
	"errors"
	"fmt"
)

// ErrNotImplemented is the sentinel wrapped by every NotImplemented error.
// Callers can test for it with errors.Is.
var ErrNotImplemented = errors.New("not implemented")

// NotImplementedError reports a feature that is specified but not yet built.
// Task names the entry in docs/tasks that tracks the work.
type NotImplementedError struct {
	Task    string
	Feature string
}

func (e *NotImplementedError) Error() string {
	return fmt.Sprintf("%s: not implemented (see task %s)", e.Feature, e.Task)
}

// Unwrap lets errors.Is(err, ErrNotImplemented) succeed.
func (e *NotImplementedError) Unwrap() error { return ErrNotImplemented }

// NotImplemented builds a NotImplementedError for the given task and feature.
func NotImplemented(task, feature string) error {
	return &NotImplementedError{Task: task, Feature: feature}
}

// TaskOf returns the task ID carried by a NotImplementedError, or "".
func TaskOf(err error) string {
	var ni *NotImplementedError
	if errors.As(err, &ni) {
		return ni.Task
	}
	return ""
}
