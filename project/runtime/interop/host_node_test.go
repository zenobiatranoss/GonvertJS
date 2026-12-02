package interop

import "testing"

func TestHostNode(t *testing.T) {
	if HostNode == "" {
		t.Fatal("empty")
	}
}
