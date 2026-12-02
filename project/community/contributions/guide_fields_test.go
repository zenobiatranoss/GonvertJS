package contributions

import "testing"

func TestGuideFields(t *testing.T) {
	g := Guide{Title: "t", Path: "p", Summary: "s"}
	if g.Summary != "s" {
		t.Fatalf("%#v", g)
	}
}
