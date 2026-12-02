package packages

import "testing"

func TestKinds(t *testing.T) {
	kinds := []Kind{KindCore, KindEncoding, KindCrypto, KindNetwork, KindSystem, KindRuntime, KindTesting, KindOther}
	seen := map[Kind]bool{}
	for _, k := range kinds {
		if k == "" || seen[k] {
			t.Fatalf("bad %q", k)
		}
		seen[k] = true
	}
}
