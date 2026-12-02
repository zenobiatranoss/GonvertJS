package interfaces

import "testing"

func TestCheckSatisfaction(t *testing.T) {
	got := MethodSet{Methods: []Method{{Name: "Read"}}}
	want := MethodSet{Methods: []Method{{Name: "Read"}, {Name: "Close"}}}
	r := CheckSatisfaction(got, want)
	if r.Satisfied {
		t.Fatal("expected unsatisfied")
	}
	if len(r.Missing) != 1 || r.Missing[0] != "Close" {
		t.Fatalf("unexpected missing: %#v", r.Missing)
	}
}
