package values

import "testing"

func TestValueType(t *testing.T) {
	v := Value{Kind: KindBool, Type: "bool"}
	if v.Type != "bool" {
		t.Fatalf("%#v", v)
	}
}
