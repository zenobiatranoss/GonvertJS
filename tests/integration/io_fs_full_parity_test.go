package integration_test

import "testing"

func TestIOFSFullAPIParity(t *testing.T) {
	runParityTest(t, `package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"time"
)

type fixedInfo struct {
	name string
	size int64
	mode fs.FileMode
	when time.Time
	dir  bool
}

func (i fixedInfo) Name() string       { return i.name }
func (i fixedInfo) Size() int64        { return i.size }
func (i fixedInfo) Mode() fs.FileMode  { return i.mode }
func (i fixedInfo) ModTime() time.Time { return i.when }
func (i fixedInfo) IsDir() bool        { return i.dir }
func (i fixedInfo) Sys() any           { return nil }

type memoryFile struct{}

func (memoryFile) Stat() (fs.FileInfo, error) { return nil, nil }
func (memoryFile) Read([]byte) (int, error)   { return 0, nil }
func (memoryFile) Close() error               { return nil }

type memoryFS struct{}

func (memoryFS) Open(name string) (fs.File, error) {
	if name != "mem.txt" {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}

	return memoryFile{}, nil
}

func (memoryFS) ReadFile(name string) ([]byte, error) {
	return []byte("memory"), nil
}

func main() {
	for _, name := range []string{".", "a/b", "/a", "a//b", "a/../b", "a/b/", "", "a\\b", "café"} {
		fmt.Println("valid", name, fs.ValidPath(name))
	}

	fmt.Println("sentinels", fs.ErrNotExist == os.ErrNotExist, fs.ErrExist == os.ErrExist,
		fs.ErrClosed == os.ErrClosed, fs.ErrPermission == os.ErrPermission)
	fmt.Println("invalid", fs.ErrInvalid, errors.Is(fs.ErrInvalid, fs.ErrInvalid))

	problem := &fs.PathError{Op: "open", Path: "x", Err: fs.ErrNotExist}
	fmt.Printf("patherror %T %v %v\n", problem, problem, errors.Is(problem, fs.ErrNotExist))

	var timed interface{ Timeout() bool } = problem
	fmt.Println("timeout", timed.Timeout())

	when := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	fileInfo := fixedInfo{name: "hello.go", size: 1234, mode: 0644, when: when}
	dirInfo := fixedInfo{name: "subdir", size: 10, mode: fs.ModeDir | 0755, when: when, dir: true}
	fmt.Println("format file", fs.FormatFileInfo(fileInfo))
	fmt.Println("format dir entry", fs.FormatDirEntry(fs.FileInfoToDirEntry(fileInfo)))
	fmt.Println("format dir", fs.FormatDirEntry(fs.FileInfoToDirEntry(dirInfo)))
	fmt.Println("nil entry", fs.FileInfoToDirEntry(nil) == nil)

	root, err := os.MkdirTemp("", "iofs")
	if err != nil {
		fmt.Println("setup", err)
		return
	}
	defer os.RemoveAll(root)

	os.WriteFile(path.Join(root, "hello.go"), []byte("hello"), 0644)
	os.WriteFile(path.Join(root, "a.txt"), []byte("a"), 0644)
	os.Mkdir(path.Join(root, "sub"), 0755)
	os.WriteFile(path.Join(root, "sub", "b.txt"), []byte("b"), 0644)

	fsys := os.DirFS(root)
	var generic fs.FS = fsys
	fmt.Println("interfaces", generic != nil, func() bool { _, ok := generic.(fs.ReadFileFS); return ok }(),
		func() bool { _, ok := generic.(fs.GlobFS); return ok }(), func() bool { _, ok := generic.(fs.SubFS); return ok }())

	content, err := fs.ReadFile(fsys, "hello.go")
	fmt.Println("read file", string(content), err)

	entries, err := fs.ReadDir(fsys, ".")
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	fmt.Println("read dir", names, err)

	info, err := fs.Stat(fsys, "sub/b.txt")
	fmt.Println("stat", info.Name(), info.Size(), info.IsDir(), err)

	matches, err := fs.Glob(fsys, "*.go")
	fmt.Println("glob", matches, err)
	matches, err = fs.Glob(fsys, "sub/*.txt")
	fmt.Println("glob nested", matches, err)
	matches, err = fs.Glob(fsys, "hello.go")
	fmt.Println("glob exact", matches, err)
	matches, err = fs.Glob(fsys, "[")
	fmt.Println("glob bad", matches, err)

	visited := []string{}
	err = fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		if entry == nil {
			visited = append(visited, name+" nil "+fmt.Sprint(err))
			return nil
		}
		visited = append(visited, name+" "+fmt.Sprint(entry.IsDir()))
		return nil
	})
	fmt.Println("walk", visited, err)

	skipped := []string{}
	err = fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		skipped = append(skipped, name)
		if name == "sub" {
			return fs.SkipDir
		}
		return nil
	})
	fmt.Println("skip dir", skipped, err)

	sub, err := fs.Sub(fsys, "sub")
	subContent, subErr := fs.ReadFile(sub, "b.txt")
	fmt.Println("sub", err, string(subContent), subErr)
	subNames, subErr := fs.ReadDir(sub, ".")
	fmt.Println("sub dir", len(subNames), subErr)
	subMatches, subErr := fs.Glob(sub, "*.txt")
	fmt.Println("sub glob", subMatches, subErr)
	badSub, badErr := fs.Sub(fsys, "..")
	fmt.Println("bad sub", badSub == nil, badErr)

	_, err = fs.ReadFile(fsys, "missing")
	fmt.Println("missing read", err)
	_, err = fs.ReadDir(fsys, "missing")
	fmt.Println("missing dir", err)
	_, err = fs.Stat(fsys, "missing")
	fmt.Println("missing stat", err)
	fmt.Println("missing is", errors.Is(err, fs.ErrNotExist), errors.Is(err, os.ErrNotExist))

	var memory fs.FS = memoryFS{}
	_, ok := memory.(fs.ReadFileFS)
	fmt.Println("memory interface", ok)
	data, err := fs.ReadFile(memory, "anything")
	fmt.Println("memory read", string(data), err)
	_, err = fs.Stat(memory, "mem.txt")
	fmt.Println("memory stat", err)
}
`)
}
