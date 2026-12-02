package emitters

// NodeEmitter emits code for a specific node kind.
type NodeEmitter interface {
	Kind() string
}
