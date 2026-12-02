package migration

import "testing"

func TestCountEmpty(t *testing.T) {
	if Count(nil) != 0 {
		t.Fatal("bad")
	}
}
