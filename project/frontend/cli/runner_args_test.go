package cli

import "testing"

type r struct{}

func (r) Run(args []string) error {
	if len(args) == 0 {
		return nil
	}
	return nil
}
func TestRunnerArgs(t *testing.T) {
	var rr Runner = r{}
	if err := rr.Run([]string{"a"}); err != nil {
		t.Fatal(err)
	}
}
