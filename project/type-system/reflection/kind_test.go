package reflection

import "testing"

func TestKinds(t *testing.T) {
	for _, k := range []Kind{KindStruct, KindInterface, KindSlice, KindMap, KindFunc} {
		if k == "" {
			t.Fatal("empty")
		}
	}
}
