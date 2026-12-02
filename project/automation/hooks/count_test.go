package hooks

import "testing"

func TestCount(t *testing.T) {
	if Count([]Hook{{}}) != 1 {
		t.Fatal("bad")
	}
}
