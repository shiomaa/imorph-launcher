package main

import (
	"errors"
	"strings"
	"testing"
)

func TestProcessGuard(t *testing.T) {
	for _, c := range []struct {
		output  string
		err     error
		allowed bool
	}{
		{"CLEAR\r\n", nil, true},
		{"LOADED", nil, false},
		{"RUNNER", nil, false},
		{"UNKNOWN", nil, false},
		{"", nil, false},
		{"CLEAR", errors.New("failed"), false},
		{"CLEAR\nLOADED", nil, false},
	} {
		if got := processGuardResult(c.output, c.err) == nil; got != c.allowed {
			t.Errorf("%q: allowed=%v", c.output, got)
		}
	}
}
func TestUpdateFailure(t *testing.T) {
	if got := updateFailure("Ошибка", ""); got != "Ошибка" {
		t.Fatal(got)
	}
	if got := updateFailure("Ошибка", `C:\GamingTools\Backup\old`); !strings.Contains(got, `C:\GamingTools\Backup\old`) {
		t.Fatal(got)
	}
}
