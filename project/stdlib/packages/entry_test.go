package packages

import "testing"

func TestEntry(t *testing.T) {
	e := Entry{Status: PackageStatus{Name: "fmt"}, Owner: "stdlib", HasShim: true}
	if !e.HasShim {
		t.Fatalf("%#v", e)
	}
}
