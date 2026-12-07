package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/zenobiatranoss/GonvertJS/compiler"
)

// durations replaces every time a run reported, since two runs of the same
// tests never take the same time and the times are the only part of what they
// say that is allowed to differ.
var durations = regexp.MustCompile(`\d+\.\d+s`)

func normalizeTestOutput(text string) string {
	return durations.ReplaceAllString(text, "TIME")
}

func TestFuzzTargetsRunSeedCorpus(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"go.mod": "module fuzzseed\n\ngo 1.24\n",
		"seed_test.go": `package fuzzseed

import "testing"

func TestPlain(t *testing.T) {}

func FuzzAdd(f *testing.F) {
	f.Add(1, 2)
	f.Add(3, 4)
	f.Fuzz(func(t *testing.T, a, b int) {
		if a+b < a {
			t.Fatalf("wrapped")
		}
	})
}

func FuzzReject(f *testing.F) {
	f.Add(1)
	f.Add(0)
	f.Fuzz(func(t *testing.T, a int) {
		if a != 0 {
			t.Errorf("rejected %d", a)
		}
	})
}
`,
	}

	for name, contents := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	goCmd := exec.Command("go", "test", "-v", ".")
	goCmd.Dir = dir

	goOutput, _ := goCmd.CombinedOutput()

	c, err := compiler.New(compiler.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	result, err := c.RunTests(dir, compiler.TestOptions{Verbose: true})
	if err != nil {
		t.Fatalf("go2js test failed to run: %v", err)
	}

	want := normalizeTestOutput(string(goOutput))
	got := normalizeTestOutput(result.Output)

	if strings.TrimSpace(got) != strings.TrimSpace(want) {
		t.Fatalf("fuzz output mismatch\ngo:\n%s\ngo2js:\n%s", want, got)
	}
}
