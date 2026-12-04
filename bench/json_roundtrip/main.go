package main

import (
	"encoding/json"
	"fmt"
)

type record struct {
	ID    int               `json:"id"`
	Name  string            `json:"name"`
	Tags  []string          `json:"tags"`
	Meta  map[string]string `json:"meta"`
	Score float64           `json:"score"`
}

func main() {
	r := record{ID: 1, Name: "go2js", Tags: []string{"a", "b", "c"}, Meta: map[string]string{"k": "v"}, Score: 1.5}
	total := 0
	for i := 0; i < 20000; i++ {
		b, err := json.Marshal(r)
		if err != nil {
			panic(err)
		}
		total += len(b)
		var out record
		if err := json.Unmarshal(b, &out); err != nil {
			panic(err)
		}
		total += out.ID
	}
	fmt.Println(total)
}
