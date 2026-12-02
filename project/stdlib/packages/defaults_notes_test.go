package packages

import "testing"

func TestDefaultStatusesNotes(t *testing.T) {
	for _, s := range DefaultStatuses() {
		if s.Notes == "" {
			t.Fatalf("%#v", s)
		}
	}
}
