package interop

import "testing"

func TestBindingFields(t *testing.T) {
	b := Binding{Package: "p", Name: "n", Host: HostBrowser, Symbol: "s"}
	if b.Symbol != "s" {
		t.Fatalf("%#v", b)
	}
}
