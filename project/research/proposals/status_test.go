package proposals

import "testing"

func TestStatuses(t *testing.T) {
	ss := []Status{StatusDraft, StatusReview, StatusAccepted, StatusRejected}
	for _, s := range ss {
		if s == "" {
			t.Fatal("empty")
		}
	}
}
