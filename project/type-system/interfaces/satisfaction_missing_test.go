package interfaces

import "testing"

func TestSatisfactionMissing(t *testing.T) {
	r := CheckSatisfaction(MethodSet{}, MethodSet{Methods: []Method{{Name: "M"}}})
	if len(r.Missing) != 1 {
		t.Fatalf("%#v", r)
	}
}
