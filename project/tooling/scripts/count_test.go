package scripts

import "testing"

func TestCount(t *testing.T) {
	if Count([]Script{{}}) != 1 {
		t.Fatal("bad")
	}
}
