package linters

import "testing"

func TestEnabled(t *testing.T) {
	got := Enabled([]Rule{{Enabled: true}, {Enabled: false}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
