package reference

import "testing"

func TestCount(t *testing.T) {
	if Count([]Entry{{}}) != 1 {
		t.Fatal("bad")
	}
}
