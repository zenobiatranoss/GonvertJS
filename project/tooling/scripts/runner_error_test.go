package scripts

import (
	"errors"
	"testing"
)

type errRunner struct{}

func (errRunner) Run(string, []string) error { return errors.New("boom") }
func TestRunnerError(t *testing.T) {
	var r Runner = errRunner{}
	if err := r.Run("x", nil); err == nil {
		t.Fatal("expected error")
	}
}
