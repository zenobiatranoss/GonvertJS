package emitters

import "testing"

func TestKindIf(t *testing.T) {
	if KindIf == "" {
		t.Fatal("empty")
	}
}
