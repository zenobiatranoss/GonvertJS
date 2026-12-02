package ci

// Gate describes a CI quality gate.
type Gate struct {
	Name     string
	Command  string
	Required bool
}
