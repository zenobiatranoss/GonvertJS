package integration

import "testing"

func TestCaseNames(t *testing.T) {
	if CaseNames([]Case{{Name: "c"}})[0] != "c" {
		t.Fatal("bad")
	}
}
