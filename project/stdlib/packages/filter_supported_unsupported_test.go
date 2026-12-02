package packages

import "testing"

func TestFilterByStatusUnsupported(t *testing.T) {
	got := FilterByStatus([]PackageStatus{{Status: StatusUnsupported}}, StatusUnsupported)
	if len(got) != 1 {
		t.Fatal(got)
	}
}
