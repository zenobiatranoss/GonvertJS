package basics

import "testing"

func TestNames(t *testing.T) {
	if len(Names([]Example{{Name: "a"}})) != 1 {
		t.Fatal("bad")
	}
}
