package threatmodels

// Model stores threats.
type Model struct{ items []Threat }

func (m *Model) Add(t Threat)   { m.items = append(m.items, t) }
func (m *Model) List() []Threat { out := make([]Threat, len(m.items)); copy(out, m.items); return out }
