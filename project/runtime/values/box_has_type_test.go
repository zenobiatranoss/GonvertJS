package values

import "testing"

func TestBoxHasTypeName(t *testing.T) {
	if !(BoxedValue{TypeName: "int"}).HasTypeName() {
		t.Fatal("expected")
	}
}
