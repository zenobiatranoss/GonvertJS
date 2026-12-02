package decisions

// Index stores ADR records.
type Index struct {
	records []Record
}

// Add appends a record.
func (i *Index) Add(r Record) { i.records = append(i.records, r) }

// List returns all records.
func (i *Index) List() []Record {
	out := make([]Record, len(i.records))
	copy(out, i.records)
	return out
}
