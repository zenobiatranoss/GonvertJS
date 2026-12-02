package audits

import "testing"

func TestAuditIsZero(t *testing.T) {
	if !(Audit{}).IsZero() {
		t.Fatal("expected")
	}
}
