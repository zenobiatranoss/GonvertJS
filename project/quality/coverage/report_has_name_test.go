package coverage

import "testing"

func TestReportHasNameField(t *testing.T) {
	if !(Report{Name: "n"}).HasNameField() {
		t.Fatal("expected")
	}
}
