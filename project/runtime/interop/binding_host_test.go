package interop

import "testing"

func TestBindingHost(t *testing.T) {
	b := Binding{Host: HostDeno}
	if b.Host != HostDeno {
		t.Fatalf("%#v", b)
	}
}
