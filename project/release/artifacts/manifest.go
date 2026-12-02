package artifacts

// Manifest stores release artifacts.
type Manifest struct{ items []Artifact }

func (m *Manifest) Add(a Artifact) { m.items = append(m.items, a) }
func (m *Manifest) List() []Artifact {
	out := make([]Artifact, len(m.items))
	copy(out, m.items)
	return out
}
