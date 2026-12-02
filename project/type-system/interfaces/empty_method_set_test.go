package interfaces

import "testing"

func TestMethodSetIsEmpty(t *testing.T) {
	if !(MethodSet{}).IsEmpty() {
		t.Fatal("expected")
	}
}
