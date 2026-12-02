package cli

import "testing"

func TestFlagDefault(t *testing.T) {
	f := Flag{Default: "d"}
	if f.Default != "d" {
		t.Fatalf("%#v", f)
	}
}
