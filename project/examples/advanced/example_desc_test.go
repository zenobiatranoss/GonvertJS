package advanced

import "testing"

func TestExampleDesc(t *testing.T) {
	e := Example{Description: "d"}
	if e.Description != "d" {
		t.Fatalf("%#v", e)
	}
}
