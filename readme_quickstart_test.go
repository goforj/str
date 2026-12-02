package str

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestReadmeQuickStart runs the documented program and checks the output beside its print calls.
func TestReadmeQuickStart(t *testing.T) {
	data, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, ok := strings.Cut(string(data), "## Quick start\n")
	if !ok {
		t.Fatal("missing README.md quick start")
	}
	_, code, ok := strings.Cut(section, "```go\n")
	code, _, closed := strings.Cut(code, "\n```")
	if !ok || !closed {
		t.Fatal("missing README quick start program")
	}
	checkReadmeProgram(t, code)
}

// checkReadmeProgram builds the README.md code in the module and runs it in a clean directory.
func checkReadmeProgram(t *testing.T, code string) {
	t.Helper()
	var output []string
	for _, line := range strings.Split(code, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "// Output: "); ok {
			output = append(output, value)
		}
	}
	if len(output) == 0 {
		t.Fatal("README.md program is missing expected output")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "main.go")
	if err := os.WriteFile(path, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	binary := filepath.Join(dir, "quickstart.exe")
	if output, err := exec.CommandContext(ctx, "go", "build", "-o", binary, path).CombinedOutput(); err != nil {
		t.Fatalf("build README.md example: %v\n%s", err, output)
	}
	cmd := exec.CommandContext(ctx, binary)
	cmd.Dir = dir
	got, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run README.md example: %v\n%s", err, got)
	}
	want := strings.Join(output, "\n")
	if strings.TrimSpace(string(got)) != want {
		t.Fatalf("README.md example output = %q, want %q", got, want)
	}
}
