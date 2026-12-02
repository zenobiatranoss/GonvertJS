package javascript

import "testing"

func TestRuntimeImport(t *testing.T) {
	i := RuntimeImport{Name: "rt", Symbol: "go2jsRuntime", Description: "runtime"}
	if i.Symbol != "go2jsRuntime" {
		t.Fatalf("unexpected: %#v", i)
	}
}
