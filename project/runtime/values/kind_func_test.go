package values

import "testing"

func TestKindFunction(t *testing.T) {
	if KindFunction == "" {
		t.Fatal("empty")
	}
}
