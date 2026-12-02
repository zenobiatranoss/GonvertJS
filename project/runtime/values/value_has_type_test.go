package values

import "testing"

func TestValueHasType(t *testing.T) {
	if !(Value{Type: "t"}).HasType() {
		t.Fatal("expected")
	}
}
