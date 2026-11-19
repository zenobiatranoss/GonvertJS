package integration_test

import "testing"

func TestFilepathEvalSymlinksAndWalkFuncParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func note(path string, info os.FileInfo, err error) error {
	if err == nil {
		fmt.Println("walk", filepath.Base(path))
	}
	return err
}

func main() {
	os.RemoveAll("evaldir")
	os.MkdirAll("evaldir/real", 0755)
	os.WriteFile("evaldir/real/file.txt", []byte("x"), 0644)
	os.Symlink("real", "evaldir/link")

	resolved, err := filepath.EvalSymlinks("evaldir/link/file.txt")
	fmt.Println(filepath.Base(resolved), err == nil)

	missing, err := filepath.EvalSymlinks("evaldir/missing")
	fmt.Println(missing == "", err != nil)

	var visit filepath.WalkFunc = note
	fmt.Println(visit != nil)
	filepath.Walk("evaldir/real", visit)
}
`)
}
