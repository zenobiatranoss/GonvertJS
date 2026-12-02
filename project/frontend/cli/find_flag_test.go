package cli

import "testing"

func TestFindFlag(t *testing.T) {
	f, ok := FindFlag([]Flag{{Name: "n"}}, "n")
	if !ok || f.Name != "n" {
		t.Fatalf("%#v %v", f, ok)
	}
}
