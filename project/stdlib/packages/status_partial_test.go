package packages

import "testing"

func TestStatusPartial(t *testing.T) {
	if StatusPartial == "" {
		t.Fatal("empty")
	}
}
