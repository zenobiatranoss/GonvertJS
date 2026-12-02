package packages

import "testing"

func TestSupportStatuses(t *testing.T) {
	statuses := []SupportStatus{StatusSupported, StatusPartial, StatusUnsupported}
	seen := map[SupportStatus]bool{}
	for _, s := range statuses {
		if s == "" || seen[s] {
			t.Fatalf("bad status %q", s)
		}
		seen[s] = true
	}
}
