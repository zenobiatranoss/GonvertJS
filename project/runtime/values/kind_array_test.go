package values

import "testing"

func TestKindArray(t *testing.T) {
	if KindArray == "" {
		t.Fatal("empty")
	}
}
