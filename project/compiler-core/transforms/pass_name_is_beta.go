package transforms

// IsBeta reports whether pass name is beta.
func (p PassName) IsBeta() bool { return p == PassBeta }
