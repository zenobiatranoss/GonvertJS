package coverage

import "testing"

func TestCount(t *testing.T) {
	if Count([]Report{{}}) != 1 {
		t.Fatal("bad")
	}
}
