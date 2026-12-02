package audits

import "testing"

func TestAuditHasSummary(t *testing.T) {
	if !(Audit{Summary: "s"}).HasSummary() {
		t.Fatal("expected")
	}
}
