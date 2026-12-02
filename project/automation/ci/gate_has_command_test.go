package ci

import "testing"

func TestGateHasCommand(t *testing.T) {
	if !(Gate{Command: "go test"}).HasCommand() {
		t.Fatal("expected")
	}
}
