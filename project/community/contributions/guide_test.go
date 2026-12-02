package contributions

import "testing"

func TestGuide(t *testing.T) {
	g := Guide{Title: "Contributing", Path: "CONTRIBUTING.md", Summary: "how"}
	if g.Title == "" {
		t.Fatalf("%#v", g)
	}
}
