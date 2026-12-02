package scripts

import "testing"

func TestScriptHasPath(t *testing.T) {
	if !(Script{Path: "p"}).HasPath() {
		t.Fatal("expected")
	}
}
