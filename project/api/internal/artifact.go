package internal

// Artifact is an intermediate compiler artifact.
type Artifact struct {
	Stage Stage
	Name  string
	Data  []byte
}
