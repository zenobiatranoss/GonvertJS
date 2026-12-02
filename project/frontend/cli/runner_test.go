package cli

import "testing"

type noopRunner struct{}

func (noopRunner) Run([]string) error { return nil }
func TestRunner(t *testing.T) {
	var r Runner = noopRunner{}
	if err := r.Run(nil); err != nil {
		t.Fatal(err)
	}
}
