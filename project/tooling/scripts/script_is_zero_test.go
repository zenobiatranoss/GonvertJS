package scripts

import "testing"

func TestScriptIsZero(t *testing.T) {
	if !(Script{}).IsZero() {
		t.Fatal("expected")
	}
}
