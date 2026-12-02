package interop

import "testing"

func TestRegistryHosts(t *testing.T) {
	var r Registry
	r.Add(Binding{Host: HostNode})
	r.Add(Binding{Host: HostNode})
	r.Add(Binding{Host: HostBrowser})
	if len(r.Hosts()) != 2 {
		t.Fatalf("%#v", r.Hosts())
	}
}
