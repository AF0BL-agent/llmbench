package main

import (
	"testing"

	"llmbench/internal"
)

func TestFirstDuplicate(t *testing.T) {
	tests := []struct {
		models []string
		want   string
	}{
		{[]string{"a", "b", "c"}, ""},
		{[]string{"a", "b", "a"}, "a"},
		{[]string{"b", "a", "b", "a"}, "b"},
		{nil, ""},
	}
	for _, tt := range tests {
		if got := firstDuplicate(tt.models); got != tt.want {
			t.Errorf("firstDuplicate(%v) = %q, want %q", tt.models, got, tt.want)
		}
	}
}

func TestExitCode(t *testing.T) {
	ok := internal.Result{Model: "a", Output: "2"}
	other := internal.Result{Model: "b", Error: "model not found"}
	timedOut := internal.Result{Model: "c", Error: "context deadline exceeded", TimedOut: true}
	tests := []struct {
		name    string
		results []internal.Result
		want    int
	}{
		{"all success", []internal.Result{ok, ok}, exitSuccess},
		{"one non-timeout error", []internal.Result{ok, other}, exitModelError},
		{"only timeouts", []internal.Result{ok, timedOut}, exitTimeout},
		{"mixed timeout and other error", []internal.Result{timedOut, other}, exitModelError},
	}
	for _, tt := range tests {
		if got := exitCode(tt.results); got != tt.want {
			t.Errorf("%s: exitCode = %d, want %d", tt.name, got, tt.want)
		}
	}
}
