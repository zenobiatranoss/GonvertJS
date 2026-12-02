package interop

import "testing"

func TestHosts(t *testing.T) {
	hosts := []Host{HostNode, HostBrowser, HostDeno}
	seen := map[Host]bool{}
	for _, h := range hosts {
		if h == "" || seen[h] {
			t.Fatalf("bad host %q", h)
		}
		seen[h] = true
	}
}
