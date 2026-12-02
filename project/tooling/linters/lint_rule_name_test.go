package linters

import "testing"

func TestRuleName(t *testing.T) {
	r := Rule{Name: "n"}
	if r.Name != "n" {
		t.Fatalf("%#v", r)
	}
}
