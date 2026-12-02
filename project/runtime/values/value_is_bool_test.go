package values

import "testing"

func TestValueIsBool(t *testing.T) {
	if !(Value{Kind: KindBool}).IsBool() {
		t.Fatal("expected")
	}
}
