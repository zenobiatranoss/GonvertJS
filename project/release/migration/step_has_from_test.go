package migration

import "testing"

func TestStepHasFrom(t *testing.T) {
	if !(Step{From: "1"}).HasFrom() {
		t.Fatal("expected")
	}
}
