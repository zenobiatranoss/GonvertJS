package main

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

type config struct {
	Title string
	Owner struct {
		Name string
	}
	Ports []int
	Debug bool
}

func main() {
	text := "title = \"T\"\ndebug = true\nports = [1, 2, 3]\n[owner]\nname = \"go2js\"\n"
	var c config
	_, err := toml.Decode(text, &c)
	fmt.Println(err == nil)
	fmt.Println(c.Title, c.Owner.Name, c.Ports, c.Debug)
}
