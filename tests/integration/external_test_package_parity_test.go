package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zenobiatranoss/GonvertJS/compiler"
)

func TestExternalTestPackageIsJoined(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"go.mod": "module extlib\n\ngo 1.24\n",
		"lib.go": `package extlib

func Add(a, b int) int { return a + b }

func Repeat(text string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += text
	}
	return out
}
`,
		"lib_test.go": `package extlib_test

import (
	"testing"

	"extlib"
)

func TestAdd(t *testing.T) {
	if got := extlib.Add(2, 3); got != 5 {
		t.Fatalf("Add = %d", got)
	}
}

func TestLogValues(t *testing.T) {
	values := []int{extlib.Add(1, 1), extlib.Add(2, 2)}
	t.Log(values)
	t.Log("repeated", extlib.Repeat("ab", 2))
}

func TestFailure(t *testing.T) {
	t.Errorf("wanted %s, got %s", "x", extlib.Repeat("y", 1))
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
		t.Fatalf("external test output mismatch\ngo:\n%s\ngo2js:\n%s", want, got)
	}
}
