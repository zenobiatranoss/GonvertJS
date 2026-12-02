package hooks

import "testing"

func TestDefaultHooks(t *testing.T) {
	if len(DefaultHooks()) == 0 {
		t.Fatal("expected hooks")
	}
}
