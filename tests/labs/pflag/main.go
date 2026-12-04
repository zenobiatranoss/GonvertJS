package main

import (
	"fmt"
	"github.com/spf13/pflag"
)

func main() {
	fs := pflag.NewFlagSet("x", pflag.ContinueOnError)
	name := fs.StringP("name", "n", "default", "name")
	n := fs.Int("n", 0, "num")
	fs.Parse([]string{"--name=ok", "--n=7", "rest"})
	fmt.Println(*name, *n, fs.Args())
}
