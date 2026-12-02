package tutorials

import "testing"

func TestTutorialTitle(t *testing.T) {
	t0 := Tutorial{Title: "T"}
	if t0.Title != "T" {
		t.Fatalf("%#v", t0)
	}
}
