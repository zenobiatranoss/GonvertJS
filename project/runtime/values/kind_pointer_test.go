package values

import "testing"

func TestKindPointer(t *testing.T) {
	if KindPointer == "" {
		t.Fatal("empty")
	}
}
