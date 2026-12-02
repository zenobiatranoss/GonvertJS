package experiments

import "testing"

func TestCount(t *testing.T) {
	if Count([]Experiment{{}}) != 1 {
		t.Fatal("bad")
	}
}
