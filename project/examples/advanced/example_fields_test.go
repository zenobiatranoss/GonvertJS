package advanced

import "testing"

func TestExampleFields(t *testing.T) {
	e := Example{Name: "n", Path: "p", Description: "d"}
	if e.Description != "d" {
		t.Fatalf("%#v", e)
	}
}
