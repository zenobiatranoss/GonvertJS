package parity

import "testing"

func TestCount(t *testing.T) {
	if Count([]Result{{}}) != 1 {
		t.Fatal("bad")
	}
}
