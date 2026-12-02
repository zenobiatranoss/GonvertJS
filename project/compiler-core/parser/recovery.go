package parser

// RecoveryMode controls how the parser behaves after syntax errors.
type RecoveryMode string

const (
	RecoveryStop     RecoveryMode = "stop"
	RecoveryContinue RecoveryMode = "continue"
)

// RecoveryPolicy configures parser error recovery.
type RecoveryPolicy struct {
	Mode           RecoveryMode
	MaxDiagnostics int
}
