package main

import (
	"fmt"
	"github.com/spf13/cobra"
)

func main() {
	var name string
	root := &cobra.Command{Use: "app"}
	sub := &cobra.Command{Use: "hello", Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("hello", name, args)
	}}
	sub.Flags().StringVar(&name, "name", "world", "name")
	root.AddCommand(sub)
	root.SetArgs([]string{"hello", "--name=go2js", "a"})
	root.Execute()
}
