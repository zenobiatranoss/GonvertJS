package packages

import "testing"

func TestEncodingPackages(t *testing.T) {
	if len(EncodingPackages()) == 0 {
		t.Fatal("empty")
	}
}
