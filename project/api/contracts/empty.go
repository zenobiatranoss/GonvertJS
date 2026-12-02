package contracts

// Empty reports whether registry is empty.
func (r *Registry) Empty() bool { return len(r.items) == 0 }
