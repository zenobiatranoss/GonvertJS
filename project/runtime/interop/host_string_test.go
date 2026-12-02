package interop

import "testing"

func TestHostString(t *testing.T) {
	if HostNode.String() != "node" {
		t.Fatal(HostNode.String())
	}
}
