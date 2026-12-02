package codegen

import "testing"

func TestUnitName(t *testing.T) {
	u := Unit{Package: "p", Name: "n"}
	if u.Name != "n" {
		t.Fatalf("%#v", u)
	}
}
