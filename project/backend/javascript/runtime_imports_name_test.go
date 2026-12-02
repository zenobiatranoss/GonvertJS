package javascript

import "testing"

func TestRuntimeImportName(t *testing.T) {
	r := RuntimeImport{Name: "n"}
	if r.Name != "n" {
		t.Fatalf("%#v", r)
	}
}
