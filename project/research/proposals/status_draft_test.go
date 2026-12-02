package proposals

import "testing"

func TestStatusDraft(t *testing.T) {
	if StatusDraft == "" {
		t.Fatal("empty")
	}
}
