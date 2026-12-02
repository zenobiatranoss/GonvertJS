package packages

import "testing"

func TestNetPackages(t *testing.T) {
	if len(NetPackages()) < 3 {
		t.Fatal("expected >=3")
	}
}
