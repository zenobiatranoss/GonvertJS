package environments

import "testing"

func TestEnvironmentName(t *testing.T) {
	e := Environment{Name: "n"}
	if e.Name != "n" {
		t.Fatalf("%#v", e)
	}
}
