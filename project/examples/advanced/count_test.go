package advanced

import "testing"

func TestCount(t *testing.T) {
	if Count([]Example{{}}) != 1 {
		t.Fatal("bad")
	}
}
