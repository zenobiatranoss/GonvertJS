package packages

import "testing"

func TestStatusString(t *testing.T) {
	if StatusSupported.String() != "supported" {
		t.Fatal(StatusSupported.String())
	}
}
