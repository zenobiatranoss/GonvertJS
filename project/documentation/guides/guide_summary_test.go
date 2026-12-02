package guides

import "testing"

func TestGuideSummary(t *testing.T) {
	g := Guide{Title: "t"}
	if g.Title == "" {
		t.Fatalf("%#v", g)
	}
}
