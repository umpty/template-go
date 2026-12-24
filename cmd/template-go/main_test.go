package main_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

//nolint:gochecknoglobals // TestMain is the only way to share it, and it is written once
var binary string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	directory, err := os.MkdirTemp("", "template-go-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	defer func() {
		if failure := os.RemoveAll(directory); failure != nil {
			fmt.Fprintln(os.Stderr, failure)
		}
	}()

	binary, err = build(directory)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)

		return 1
	}

	return m.Run()
}

func TestAnswersArguments(t *testing.T) {
	t.Parallel()

	const usage = "usage: template-go "

	for _, test := range []struct {
		name      string
		arguments []string
		code      int
		stdout    string
		stderr    string
	}{
		{name: "greeting", stdout: "hello, world\n"},
		{name: "help", arguments: []string{"--help"}, stdout: usage},
		{name: "short help", arguments: []string{"-h"}, stdout: usage},
		{name: "version", arguments: []string{"--version"}, stdout: "template-go "},
		{name: "unknown option", arguments: []string{"--unknown"}, code: 2, stderr: usage},
		{name: "unexpected argument", arguments: []string{"unknown"}, code: 2, stderr: usage},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var stdout, stderr strings.Builder

			command := exec.CommandContext(t.Context(), binary, test.arguments...)
			command.Stdout = &stdout
			command.Stderr = &stderr

			if got := exitCode(t, command.Run()); got != test.code {
				t.Errorf("exit code = %d, want %d", got, test.code)
			}

			expect(t, "stdout", stdout.String(), test.stdout)
			expect(t, "stderr", stderr.String(), test.stderr)
		})
	}
}

func TestFailsWhenOutputCannotBeWritten(t *testing.T) {
	t.Parallel()

	readOnly, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("open %s: %v", os.DevNull, err)
	}

	t.Cleanup(func() { closeFile(t, readOnly) })

	var stderr strings.Builder

	command := exec.CommandContext(t.Context(), binary)
	command.Stdout = readOnly
	command.Stderr = &stderr

	if got := exitCode(t, command.Run()); got != 1 {
		t.Errorf("exit code = %d, want 1", got)
	}

	expect(t, "stderr", stderr.String(), "template-go: ")
}

func TestStopsQuietlyWhenOutputIsClosed(t *testing.T) {
	t.Parallel()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	t.Cleanup(func() { closeFile(t, writer) })
	closeFile(t, reader)

	var stderr strings.Builder

	command := exec.CommandContext(t.Context(), binary)
	command.Stdout = writer
	command.Stderr = &stderr

	err = command.Run()
	if runtime.GOOS == "windows" {
		if err != nil {
			t.Errorf("run: %v, want success", err)
		}
	} else if !killedBy(err, syscall.SIGPIPE) {
		t.Errorf("run: %v, want %v", err, syscall.SIGPIPE)
	}

	expect(t, "stderr", stderr.String(), "")
}

func expect(t *testing.T, stream, got, want string) {
	t.Helper()

	if want == "" && got != "" || !strings.Contains(got, want) {
		t.Errorf("%s = %q, want %q", stream, got, want)
	}
}

func exitCode(t *testing.T, err error) int {
	t.Helper()

	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode()
	}

	if err != nil {
		t.Fatalf("run: %v", err)
	}

	return 0
}

func killedBy(err error, signal syscall.Signal) bool {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return false
	}

	status, ok := exit.Sys().(syscall.WaitStatus)

	return ok && status.Signaled() && status.Signal() == signal
}

func closeFile(t *testing.T, file *os.File) {
	t.Helper()

	if err := file.Close(); err != nil {
		t.Errorf("close %s: %v", file.Name(), err)
	}
}

// build also runs the program once. The first run writes the coverage description that all later ones share, and
// processes that do so at the same time get in each other's way.
func build(directory string) (string, error) {
	path := filepath.Join(directory, "template-go")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}

	arguments := []string{"build", "-o", path}
	if os.Getenv("GOCOVERDIR") != "" {
		arguments = append(arguments, "-cover", "-covermode=atomic")
	}

	ctx := context.Background()

	if output, err := exec.CommandContext(ctx, "go", arguments...).CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build: %w\n%s", err, output)
	}

	if output, err := exec.CommandContext(ctx, path, "--version").CombinedOutput(); err != nil {
		return "", fmt.Errorf("first run: %w\n%s", err, output)
	}

	return path, nil
}
