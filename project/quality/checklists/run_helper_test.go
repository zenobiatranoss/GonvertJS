package checklists

import "testing"

func TestNewRun(t *testing.T) {
	r := NewRun("r", []Item{{Label: "a", Required: false}})
	if r.Name != "r" || len(r.Items) != 1 {
		t.Fatalf("unexpected: %#v", r)
	}
}
