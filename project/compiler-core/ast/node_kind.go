package ast

// NodeKind identifies an AST node kind.
type NodeKind string

const (
	KindFile     NodeKind = "file"
	KindFuncDecl NodeKind = "func_decl"
	KindIdent    NodeKind = "ident"
	KindCall     NodeKind = "call"
)
