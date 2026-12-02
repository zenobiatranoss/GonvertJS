package javascript

import "testing"

func TestHelper(t *testing.T) {
	h := Helper{Name: "go2jsRuntime", Deps: []string{"stack"}}
	if h.Name != "go2jsRuntime" || len(h.Deps) != 1 {
		t.Fatalf("unexpected: %#v", h)
	}
}
