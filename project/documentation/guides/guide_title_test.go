package guides

import "testing"

func TestGuideTitle(t *testing.T) {
	g := Guide{Title: "T"}
	if g.Title != "T" {
		t.Fatalf("%#v", g)
	}
}
