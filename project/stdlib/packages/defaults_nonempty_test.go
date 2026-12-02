package packages

import "testing"

func TestDefaultStatusesNonEmpty(t *testing.T) {
	if len(DefaultStatuses()) < 10 {
		t.Fatal("too small")
	}
}
