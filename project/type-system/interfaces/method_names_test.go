package interfaces

import "testing"

func TestMethodNames(t *testing.T) {
	got := MethodNames(MethodSet{Methods: []Method{{Name: "A"}}})
	if got[0] != "A" {
		t.Fatal(got)
	}
}
