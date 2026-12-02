package parser

// Options configures parser behavior.
type Options struct {
	Recovery      RecoveryPolicy
	ParseComments bool
}
