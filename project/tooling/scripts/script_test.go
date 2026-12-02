package scripts

import "testing"

func TestScript(t *testing.T) {
	s := Script{Name: "build", Path: "scripts/build.sh", Description: "build"}
	if s.Name != "build" {
		t.Fatalf("unexpected: %#v", s)
	}
}
