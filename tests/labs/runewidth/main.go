package main

import (
	"fmt"

	"github.com/mattn/go-runewidth"
)

func main() {
	for _, s := range []string{"abc", "日本語", "🙂", "a日本b"} {
		fmt.Println(runewidth.StringWidth(s))
	}
	fmt.Println(runewidth.Truncate("日本語abc", 5, "..."))
	fmt.Println(runewidth.FillRight("ab", 5))
}
