package incidents

import "testing"

func TestLogEmpty(t *testing.T) {
	var l Log
	if len(l.List()) != 0 {
		t.Fatal("expected empty")
	}
}
