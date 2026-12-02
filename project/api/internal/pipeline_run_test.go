package internal

import "testing"

type p struct{}

func (p) Run() error { return nil }
func TestPipelineRun(t *testing.T) {
	var pl Pipeline = p{}
	if err := pl.Run(); err != nil {
		t.Fatal(err)
	}
}
