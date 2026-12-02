package checklists

import "testing"

func TestRunName(t *testing.T) {
	r := Run{Name: "r"}
	if r.Name != "r" {
		t.Fatalf("%#v", r)
	}
}
