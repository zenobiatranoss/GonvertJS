package migration

import "testing"

func TestCount(t *testing.T) {
	if Count([]Step{{}, {}}) != 2 {
		t.Fatal("bad")
	}
}
