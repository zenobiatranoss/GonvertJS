package checklists

import "testing"

func TestRunPending(t *testing.T) {
	r := Run{Items: []Item{{Label: "a", Required: true, Done: false}, {Label: "b", Required: true, Done: true}}}
	if len(r.Pending()) != 1 {
		t.Fatalf("%#v", r.Pending())
	}
}
