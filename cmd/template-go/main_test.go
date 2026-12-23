package main_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPrintsGreeting(t *testing.T) {
	t.Parallel()

	output, err := exec.CommandContext(t.Context(), build(t)).Output()
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if got, want := string(output), "hello, world\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestFailsWhenOutputCannotBeWritten(t *testing.T) {
	t.Parallel()

	readOnly, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}

	t.Cleanup(func() {
		if err := readOnly.Close(); err != nil {
			t.Errorf("close %s: %v", os.DevNull, err)
		}
	})

	var stderr strings.Builder

	command := exec.CommandContext(t.Context(), build(t))
	command.Stdout = readOnly
	command.Stderr = &stderr

	var exit *exec.ExitError
	if err := command.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("run: %v, want exit status 1", err)
	}

	if got, prefix := stderr.String(), "template-go: "; !strings.HasPrefix(got, prefix) {
		t.Errorf("stderr = %q, want prefix %q", got, prefix)
	}
}

func build(t *testing.T) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), "template-go")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	arguments := []string{"build", "-o", binary}
	if os.Getenv("GOCOVERDIR") != "" {
		arguments = append(arguments, "-cover", "-covermode=atomic")
	}

	if output, err := exec.CommandContext(t.Context(), "go", arguments...).CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}

	return binary
}
