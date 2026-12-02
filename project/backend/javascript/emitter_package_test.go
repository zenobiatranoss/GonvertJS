package javascript

import "testing"

func TestEmitRequestPackage(t *testing.T) {
	r := EmitRequest{PackageName: "p"}
	if r.PackageName != "p" {
		t.Fatalf("%#v", r)
	}
}
