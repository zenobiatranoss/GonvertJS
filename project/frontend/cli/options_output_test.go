package cli

import "testing"

func TestOptionsOutput(t *testing.T) {
	o := Options{Output: "o"}
	if o.Output != "o" {
		t.Fatalf("%#v", o)
	}
}
