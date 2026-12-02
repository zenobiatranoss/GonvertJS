package interop

import "testing"

func TestHostBrowser(t *testing.T) {
	if HostBrowser == "" {
		t.Fatal("empty")
	}
}
