package threatmodels

// HasAsset reports whether threat has asset.
func (t Threat) HasAsset() bool { return t.Asset != "" }
