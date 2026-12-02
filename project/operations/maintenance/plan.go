package maintenance

// Plan stores maintenance tasks.
type Plan struct{ items []Task }

func (p *Plan) Add(t Task)   { p.items = append(p.items, t) }
func (p *Plan) List() []Task { out := make([]Task, len(p.items)); copy(out, p.items); return out }
