package emitters

import "testing"

func TestKindFor(t *testing.T) {
	if KindFor == "" {
		t.Fatal("empty")
	}
}
