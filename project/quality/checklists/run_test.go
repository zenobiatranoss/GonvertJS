package checklists

import "testing"

func TestRunComplete(t *testing.T) {
	r := Run{Items: []Item{{Label: "a", Required: true, Done: true}, {Label: "b", Required: false, Done: false}}}
	if !r.Complete() {
		t.Fatal("expected complete")
	}
	r.Items[0].Done = false
	if r.Complete() {
		t.Fatal("expected incomplete")
	}
}
