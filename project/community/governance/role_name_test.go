package governance

import "testing"

func TestRoleName(t *testing.T) {
	r := Role{Name: "n"}
	if r.Name != "n" {
		t.Fatalf("%#v", r)
	}
}
