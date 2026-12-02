package scripts

import "testing"

func TestScriptHasName(t *testing.T) {
	if !(Script{Name: "n"}).HasName() {
		t.Fatal("expected")
	}
}
