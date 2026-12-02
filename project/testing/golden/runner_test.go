package golden

import "testing"

type noopRunner struct{}

func (noopRunner) Run([]Case) error { return nil }

func TestRunner(t *testing.T) {
	var r Runner = noopRunner{}
	if err := r.Run(nil); err != nil {
		t.Fatal(err)
	}
}
