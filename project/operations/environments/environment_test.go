package environments

import "testing"

func TestEnvironment(t *testing.T) {
	e := Environment{Name: "n", Platform: "node", Version: "20"}
	if e.Platform != "node" {
		t.Fatalf("%#v", e)
	}
}
