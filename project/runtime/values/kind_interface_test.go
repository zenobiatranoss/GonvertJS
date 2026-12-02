package values

import "testing"

func TestKindInterface(t *testing.T) {
	if KindInterface == "" {
		t.Fatal("empty")
	}
}
