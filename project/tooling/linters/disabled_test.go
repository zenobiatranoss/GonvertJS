package linters

import "testing"

func TestDisabled(t *testing.T) {
	got := Disabled([]Rule{{Enabled: true}, {Enabled: false}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
