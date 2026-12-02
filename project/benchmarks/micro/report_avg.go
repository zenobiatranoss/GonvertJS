package micro

// AverageNsPerOp returns average ns/op, or 0 when empty.
func (r Report) AverageNsPerOp() int64 {
	if len(r.Results) == 0 {
		return 0
	}
	var sum int64
	for _, res := range r.Results {
		sum += res.NsPerOp
	}
	return sum / int64(len(r.Results))
}
