package scripts

import "testing"

func TestScriptPath(t *testing.T) {
	s := Script{Path: "p"}
	if s.Path != "p" {
		t.Fatalf("%#v", s)
	}
}
