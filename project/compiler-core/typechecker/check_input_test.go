package typechecker

import "testing"

func TestCheckInput(t *testing.T) {
	i := CheckInput{}
	if i.Files != nil {
		t.Fatalf("%#v", i)
	}
}
