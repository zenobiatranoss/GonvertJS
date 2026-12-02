package values

import "testing"

func TestAllKinds(t *testing.T) {
	if len(AllKinds()) == 0 {
		t.Fatal("empty")
	}
}
