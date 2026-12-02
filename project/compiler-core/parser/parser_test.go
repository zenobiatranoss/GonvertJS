package parser

import (
	"go/ast"
	"testing"
)

type noopParser struct{}

func (noopParser) Parse(SourceFile) (ParseResult, error) { return ParseResult{File: &ast.File{}}, nil }
func TestParser(t *testing.T) {
	var p Parser = noopParser{}
	r, err := p.Parse(SourceFile{})
	if err != nil || r.File == nil {
		t.Fatal(err)
	}
}
