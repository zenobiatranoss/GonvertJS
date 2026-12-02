package threatmodels

import "testing"

func TestCount(t *testing.T) {
	if Count([]Threat{{}}) != 1 {
		t.Fatal("bad")
	}
}
