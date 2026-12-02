package environments

import "testing"

func TestHasPlatform(t *testing.T) {
	if !HasPlatform([]Environment{{Platform: "linux"}}, "linux") {
		t.Fatal("expected")
	}
}
