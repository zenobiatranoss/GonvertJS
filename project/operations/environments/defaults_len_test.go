package environments

import "testing"

func TestDefaultsLen(t *testing.T) {
	if len(DefaultEnvironments()) < 1 {
		t.Fatal("empty")
	}
}
