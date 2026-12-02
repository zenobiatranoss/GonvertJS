package packages

import "testing"

func TestUnsupported(t *testing.T) {
	got := Unsupported([]PackageStatus{{Status: StatusUnsupported}, {Status: StatusSupported}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
