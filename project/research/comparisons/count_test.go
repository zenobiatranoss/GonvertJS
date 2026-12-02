package comparisons

import "testing"

func TestCount(t *testing.T) {
	if Count([]Comparison{{}}) != 1 {
		t.Fatal("bad")
	}
}
