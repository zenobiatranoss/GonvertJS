package checklists

import "testing"

func TestLabels(t *testing.T) {
	if Labels([]Item{{Label: "l"}})[0] != "l" {
		t.Fatal("bad")
	}
}
