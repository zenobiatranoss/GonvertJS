package tutorials

import "testing"

func TestCount(t *testing.T) {
	if Count([]Tutorial{{}}) != 1 {
		t.Fatal("bad")
	}
}
