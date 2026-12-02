package values

import "testing"

func TestKindString(t *testing.T) {
	if string(KindString) != "string" {
		t.Fatal(KindString)
	}
}
