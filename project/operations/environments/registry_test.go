package environments

import "testing"

func TestRegistry(t *testing.T) {
	var r Registry
	r.Add(Environment{Name: "dev", Platform: "node", Version: "22"})
	if len(r.List()) != 1 {
		t.Fatal("expected env")
	}
}
