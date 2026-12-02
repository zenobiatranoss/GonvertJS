package javascript

import "testing"

func TestEmitRequestHasPackage(t *testing.T) {
	if !(EmitRequest{PackageName: "p"}).HasPackage() {
		t.Fatal("expected")
	}
}
