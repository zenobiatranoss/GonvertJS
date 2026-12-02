package cli

import "testing"

func TestOptionsModule(t *testing.T) {
	o := Options{Module: "esm"}
	if o.Module != "esm" {
		t.Fatalf("%#v", o)
	}
}
