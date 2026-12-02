package scripts

import "testing"

func TestScriptHasDescription(t *testing.T) {
	if !(Script{Description: "d"}).HasDescription() {
		t.Fatal("expected")
	}
}
