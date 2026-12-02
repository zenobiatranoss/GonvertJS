package packages

import "testing"

func TestCryptoPackages(t *testing.T) {
	if len(CryptoPackages()) == 0 {
		t.Fatal("empty")
	}
}
