package maintenance

import "testing"

func TestCount(t *testing.T) {
	if Count([]Task{{}}) != 1 {
		t.Fatal("bad")
	}
}
