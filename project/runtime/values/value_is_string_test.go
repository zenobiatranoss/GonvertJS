package values

import "testing"

func TestValueIsString(t *testing.T) {
	if !(Value{Kind: KindString}).IsString() {
		t.Fatal("expected")
	}
}
