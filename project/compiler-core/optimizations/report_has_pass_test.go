package optimizations

import "testing"

func TestReportHasPass(t *testing.T) {
	if !(Report{Pass: "p"}).HasPass() {
		t.Fatal("expected")
	}
}
