package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
)

func main() {
	corpus := flag.String("corpus", "tests/fuzz/testdata", "directory of .go seed programs")
	go2js := flag.String("go2js", "./bin/go2js", "path to go2js binary")
	flag.Parse()

	files, err := filepath.Glob(filepath.Join(*corpus, "*.go"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	sort.Strings(files)
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no corpus files")
		os.Exit(2)
	}

	failed := 0
	for _, file := range files {
		name := filepath.Base(file)
		goOut, goErr := runCmd("", "go", "run", file)
		if goErr != nil {
			fmt.Printf("SKIP %s (go run failed): %v\n%s\n", name, goErr, goOut)
			continue
		}
		tmp, err := os.MkdirTemp("", "go2js-fuzz-*")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		jsFile := filepath.Join(tmp, "out.js")
		buildOut, buildErr := runCmd("", *go2js, "-module", "commonjs", "-o", jsFile, file)
		if buildErr != nil {
			fmt.Printf("FAIL %s (compile)\n%s\n", name, buildOut)
			failed++
			os.RemoveAll(tmp)
			continue
		}
		jsOut, jsErr := runCmd("", "node", jsFile)
		os.RemoveAll(tmp)
		if jsErr != nil {
			fmt.Printf("FAIL %s (node)\n%s\n", name, jsOut)
			failed++
			continue
		}
		if goOut != jsOut {
			fmt.Printf("FAIL %s (diff)\n--- go\n%s--- js\n%s", name, goOut, jsOut)
			failed++
			continue
		}
		fmt.Printf("OK %s\n", name)
	}

	fmt.Printf("corpus=%d failed=%d\n", len(files), failed)
	if failed > 0 {
		os.Exit(1)
	}
}

func runCmd(dir string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}
