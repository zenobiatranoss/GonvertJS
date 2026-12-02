package values

import "testing"

func TestValueIsEmpty(t *testing.T) {
	if !(Value{}).IsEmpty() {
		t.Fatal("expected")
	}
}
