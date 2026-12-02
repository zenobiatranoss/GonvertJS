package interfaces

import "testing"

func TestMethodCount(t *testing.T) {
	if MethodCount(MethodSet{Methods: []Method{{}}}) != 1 {
		t.Fatal("bad")
	}
}
