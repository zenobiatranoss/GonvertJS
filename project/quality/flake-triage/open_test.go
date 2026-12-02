package flaketriage

import "testing"

func TestOpen(t *testing.T) {
	got := Open([]Flake{{Status: string(StatusOpen)}, {Status: string(StatusFixed)}})
	if len(got) != 1 {
		t.Fatalf("%#v", got)
	}
}
