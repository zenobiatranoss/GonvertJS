package incidents

// Log stores incidents.
type Log struct{ items []Incident }

func (l *Log) Add(i Incident) { l.items = append(l.items, i) }
func (l *Log) List() []Incident {
	out := make([]Incident, len(l.items))
	copy(out, l.items)
	return out
}
