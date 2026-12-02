package governance

import "testing"

func TestRolePerm(t *testing.T) {
	r := Role{Permissions: []string{"x"}}
	if len(r.Permissions) != 1 {
		t.Fatalf("%#v", r)
	}
}
