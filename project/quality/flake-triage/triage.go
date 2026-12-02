package flaketriage

// Triage stores flaky test records.
type Triage struct{ items []Flake }

func (t *Triage) Add(f Flake)   { t.items = append(t.items, f) }
func (t *Triage) List() []Flake { out := make([]Flake, len(t.items)); copy(out, t.items); return out }
