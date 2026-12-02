package generators

// Contract describes generator behavior.
type Contract struct {
	Name          string
	Input         string
	Output        string
	Deterministic bool
}
