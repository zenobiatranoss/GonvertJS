package values

import "testing"

func TestKindString(t *testing.T) {
	if KindBool.String() != "bool" {
		t.Fatal(KindBool.String())
	}
}
