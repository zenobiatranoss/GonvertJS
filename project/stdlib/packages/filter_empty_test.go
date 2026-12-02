package packages

import "testing"

func TestFilterByStatusEmpty(t *testing.T) {
	if len(FilterByStatus(nil, StatusSupported)) != 0 {
		t.Fatal("expected empty")
	}
}
