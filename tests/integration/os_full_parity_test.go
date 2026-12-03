package integration_test

import (
	"runtime"
	"testing"
)

func TestOSFullAPIParity(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("os parity test compares against Linux-oriented JS runtime values")
	}
	runParityTest(t, `package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	fmt.Println("separator", os.IsPathSeparator('/'), os.IsPathSeparator('\\'), os.PathSeparator, os.PathListSeparator, os.DevNull)

	var info os.FileInfo
	var entry os.DirEntry
	var mode os.FileMode
	var file os.File
	var rootValue os.Root
	var state os.ProcessState
	var pathError *os.PathError
	var signal os.Signal
	fmt.Println("zero", info == nil, entry == nil, mode == os.ModePerm, pathError == nil, signal == nil)
	_ = file
	_ = rootValue
	_ = state

	fmt.Println("seek", os.SEEK_SET, os.SEEK_CUR, os.SEEK_END)
	fmt.Println("errors", os.ErrInvalid.Error(), os.ErrNoDeadline.Error(), os.ErrProcessDone.Error())

	os.Clearenv()
	os.Setenv("HOME", "/tmp")
	os.Setenv("XDG_CACHE_HOME", "/tmp/cache")
	os.Setenv("XDG_CONFIG_HOME", "/tmp/config")
	os.Setenv("GO2JS_OS_X", "value")
	value, present := os.LookupEnv("GO2JS_OS_X")
	fmt.Println("env", value, present, os.Getenv("GO2JS_OS_X"))
	os.Unsetenv("GO2JS_OS_X")
	_, present = os.LookupEnv("GO2JS_OS_X")
	fmt.Println("unset", present)

	expanded := os.Expand("$A/${B}/$C/${}", func(name string) string {
		switch name {
		case "A":
			return "one"
		case "B":
			return "two"
		}
		return ""
	})
	fmt.Println("expand", expanded)
	fmt.Println("expandenv", os.ExpandEnv("$GO2JS_OS_Y/${GO2JS_OS_Y}/$MISSING"))

	fmt.Println("identity", os.Getpid() > 0, os.Getppid() > 0, os.Getuid() >= 0, os.Geteuid() >= 0, os.Getgid() >= 0, os.Getegid() >= 0)
	groups, err := os.Getgroups()
	fmt.Println("groups", err == nil, len(groups) >= 0)
	fmt.Println("page", os.Getpagesize())
	wd, err := os.Getwd()
	fmt.Println("wd", err == nil, len(wd) > 0)
	fmt.Println("chdir", os.Chdir(".") == nil)
	host, err := os.Hostname()
	fmt.Println("host", err == nil, len(host) > 0)
	exe, err := os.Executable()
	fmt.Println("exe", err == nil, len(exe) > 0)
	home, err := os.UserHomeDir()
	fmt.Println("home", err == nil, len(home) > 0)
	cache, err := os.UserCacheDir()
	fmt.Println("cache", err == nil, len(cache) > 0)
	config, err := os.UserConfigDir()
	fmt.Println("config", err == nil, len(config) > 0)
	fmt.Println("args", len(os.Args) > 0)

	fmt.Println("classification", os.IsExist(os.ErrExist), os.IsNotExist(os.ErrNotExist), os.IsPermission(os.ErrPermission), os.IsTimeout(nil))

	stat, err := os.Stat("main.go")
	fmt.Println("stat", err == nil, stat.Name() == "main.go")
	lstat, err := os.Lstat("main.go")
	fmt.Println("lstat", err == nil, lstat.Name() == "main.go")
	fmt.Println("same", os.SameFile(stat, stat), os.SameFile(stat, lstat), os.SameFile(nil, nil))
	entries, err := os.ReadDir(".")
	fmt.Println("readdir", err == nil, len(entries) > 0)

	temp, err := os.MkdirTemp("", "go2js-os-full")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(temp)
	source := temp + "/src"
	if err := os.MkdirAll(source, 0755); err != nil {
		panic(err)
	}
	fmt.Println("chown", os.Chown(source, -1, -1) == nil, os.Lchown(source, -1, -1) == nil)
	fmt.Println("copyfs", os.CopyFS(temp+"/dest", os.DirFS(source)) == nil)

	opened, err := os.OpenInRoot(".", "main.go")
	fmt.Println("openroot file", err == nil, opened != nil)
	if opened != nil {
		opened.Close()
	}
	root, err := os.OpenRoot(".")
	fmt.Println("openroot", err == nil, root != nil, root.Name() == ".")
	fmt.Println("rootclose", root.Close() == nil)

	stream, err := os.NewFile(1, "stdout"), error(nil)
	fmt.Println("newfile", stream != nil, err == nil, stream.Name() == "stdout")

	reader, writer, err := os.Pipe()
	fmt.Println("pipe", reader != nil, writer != nil, err == nil)

	process, err := os.FindProcess(os.Getpid())
	fmt.Println("process", err == nil, process != nil, process.Pid == os.Getpid())

	attr := os.ProcAttr{Dir: ".", Env: []string{"A=B"}, Files: []*os.File{stream}}
	fmt.Println("procattr", attr.Dir, len(attr.Env), len(attr.Files))

	link := os.LinkError{Op: "link", Old: "a", New: "b", Err: os.ErrExist}
	fmt.Println("link", link.Error(), errors.Is(link.Unwrap(), os.ErrExist))
	syscallError, ok := os.NewSyscallError("write", os.ErrInvalid).(*os.SyscallError)
	fmt.Println("syscall", ok, syscallError.Error(), syscallError.Timeout(), errors.Is(syscallError.Unwrap(), os.ErrInvalid))

	if false {
		os.StartProcess("true", []string{"true"}, &os.ProcAttr{})
		os.Exit(0)
	}
	fmt.Println("done")
}`)
}
