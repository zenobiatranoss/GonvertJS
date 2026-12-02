package migration

// Plan stores migration steps.
type Plan struct{ items []Step }

func (p *Plan) Add(s Step)   { p.items = append(p.items, s) }
func (p *Plan) List() []Step { out := make([]Step, len(p.items)); copy(out, p.items); return out }
