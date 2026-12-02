package interop

import "testing"

func TestRegistry(t *testing.T) {
	var r Registry
	r.Add(Binding{Package: "syscall/js", Name: "Global", Host: HostBrowser, Symbol: "globalThis"})
	if len(r.List()) != 1 {
		t.Fatal("expected binding")
	}
}
