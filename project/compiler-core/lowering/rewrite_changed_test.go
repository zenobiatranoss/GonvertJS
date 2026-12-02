package lowering

import "testing"

func TestRewriteResultChanged(t *testing.T) {
	r := RewriteResult{Changed: true}
	if !r.Changed {
		t.Fatalf("%#v", r)
	}
}
