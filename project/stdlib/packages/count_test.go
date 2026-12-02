package packages

import "testing"

func TestCountByStatus(t *testing.T) {
	n := CountByStatus([]PackageStatus{{Status: StatusSupported}, {Status: StatusPartial}}, StatusSupported)
	if n != 1 {
		t.Fatal(n)
	}
}
