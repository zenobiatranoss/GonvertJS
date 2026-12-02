package packages

import "testing"

func TestLookupStatusMissing(t *testing.T) {
	if _, ok := LookupStatus(nil, "x"); ok {
		t.Fatal("expected false")
	}
}
