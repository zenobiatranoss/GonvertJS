package interop

import "testing"

type nodeAdapter struct{}

func (nodeAdapter) Host() Host           { return HostNode }
func (nodeAdapter) Supports(string) bool { return true }
func TestAdapter(t *testing.T) {
	var a Adapter = nodeAdapter{}
	if a.Host() != HostNode {
		t.Fatal(a.Host())
	}
}
