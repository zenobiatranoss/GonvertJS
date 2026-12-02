package packages

import "testing"

func TestSupported(t *testing.T) {
	got := Supported([]PackageStatus{{Status: StatusSupported}, {Status: StatusPartial}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
