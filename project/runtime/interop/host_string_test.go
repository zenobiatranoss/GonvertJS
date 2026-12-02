package interop

import "testing"

func TestHostValues(t *testing.T) {
	if string(HostNode) != "node" {
		t.Fatal(HostNode)
	}
}
