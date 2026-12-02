package generators

import "testing"

func TestCount(t *testing.T) {
	if Count([]Contract{{}, {}}) != 2 {
		t.Fatal("bad")
	}
}
