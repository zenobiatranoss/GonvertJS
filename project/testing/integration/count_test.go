package integration

import "testing"

func TestCount(t *testing.T) {
	if Count([]Case{{}}) != 1 {
		t.Fatal("bad")
	}
}
