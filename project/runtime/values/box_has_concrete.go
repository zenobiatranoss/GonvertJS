package values

// HasConcrete reports whether boxed value has concrete value.
func (b BoxedValue) HasConcrete() bool { return b.Concrete != nil }
