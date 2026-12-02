package environments

import "testing"

func TestDefaultEnvironments(t *testing.T) {
	envs := DefaultEnvironments()
	if len(envs) != 3 {
		t.Fatalf("unexpected count: %d", len(envs))
	}
}
