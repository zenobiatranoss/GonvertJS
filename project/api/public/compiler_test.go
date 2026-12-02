package public

import "testing"

type noopCompiler struct{}

func (noopCompiler) Compile(req CompileRequest) (CompileResult, error) {
	return CompileResult{OutputPath: req.OutputPath}, nil
}

func TestCompilerInterface(t *testing.T) {
	var c Compiler = noopCompiler{}
	res, err := c.Compile(CompileRequest{OutputPath: "out.js"})
	if err != nil || res.OutputPath != "out.js" {
		t.Fatalf("unexpected: %#v %v", res, err)
	}
}
