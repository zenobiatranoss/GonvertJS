package scripts

import "testing"

func TestScriptFields(t *testing.T) {
	s := Script{Name: "build", Path: "b.sh", Description: "desc"}
	if s.Path != "b.sh" {
		t.Fatalf("%#v", s)
	}
}
