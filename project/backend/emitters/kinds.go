package emitters

// Common node kind constants.
const (
	KindFuncDecl = "func_decl"
	KindIf       = "if"
	KindFor      = "for"
	KindSwitch   = "switch"
)

// CommonKinds returns common node kinds.
func CommonKinds() []string {
	return []string{KindFuncDecl, KindIf, KindFor, KindSwitch}
}
