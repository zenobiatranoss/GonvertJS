package packages

import "testing"

func TestPartial(t *testing.T) {
	got := Partial([]PackageStatus{{Status: StatusPartial}, {Status: StatusSupported}})
	if len(got) != 1 {
		t.Fatal(got)
	}
}
