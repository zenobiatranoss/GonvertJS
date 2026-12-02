package scripts

import "testing"

func TestScriptDesc(t *testing.T) {
	s := Script{Description: "d"}
	if s.Description != "d" {
		t.Fatalf("%#v", s)
	}
}
