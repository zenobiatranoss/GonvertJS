package codegen

import "testing"

func TestUnitPackage(t *testing.T) {
	u := Unit{Package: "p"}
	if u.Package != "p" {
		t.Fatalf("%#v", u)
	}
}
