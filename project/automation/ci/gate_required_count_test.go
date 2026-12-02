package ci

import "testing"

func TestRequiredCount(t *testing.T) {
	if RequiredCount([]Gate{{Required: true}, {}}) != 1 {
		t.Fatal("bad")
	}
}
