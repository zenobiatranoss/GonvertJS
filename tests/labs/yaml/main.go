package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
)

type C struct {
	Name string `yaml:"name"`
	Age  int    `yaml:"age"`
}

func main() {
	var c C
	err := yaml.Unmarshal([]byte("name: A\nage: 3\n"), &c)
	fmt.Println(c, err)
	b, err2 := yaml.Marshal(c)
	fmt.Println(string(b), err2)
}
