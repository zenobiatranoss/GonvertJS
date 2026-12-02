package interop

import "testing"

func TestBinding(t *testing.T) {
	b := Binding{Package: "p", Name: "N", Host: HostNode, Symbol: "s"}
	if b.Host != HostNode {
		t.Fatalf("unexpected: %#v", b)
	}
}
