package scripts

import "testing"

type noopRunner struct{}

func (noopRunner) Run(string, []string) error { return nil }
func TestRunner(t *testing.T) {
	var r Runner = noopRunner{}
	if err := r.Run("build", nil); err != nil {
		t.Fatal(err)
	}
}
