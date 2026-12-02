package values

import "testing"

func TestKindNumber(t *testing.T) {
	if KindNumber == "" {
		t.Fatal("empty")
	}
}
