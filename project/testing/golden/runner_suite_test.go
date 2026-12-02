package golden

import "testing"

type r struct{}

func (r) Run(cases []Case) error { _ = cases; return nil }
func TestRunnerSuite(t *testing.T) {
	var rr Runner = r{}
	if err := rr.Run([]Case{{Name: "c"}}); err != nil {
		t.Fatal(err)
	}
}
