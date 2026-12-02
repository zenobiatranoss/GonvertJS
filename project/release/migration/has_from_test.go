package migration

import "testing"

func TestHasFrom(t *testing.T) {
	if !HasFrom([]Step{{From: "1"}}, "1") {
		t.Fatal("expected")
	}
}
