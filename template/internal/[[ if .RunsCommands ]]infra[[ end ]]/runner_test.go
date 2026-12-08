package infra_test

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"[[ .GoModule ]]/internal/infra"
)

func TestExecRunner_Output(t *testing.T) {
	var stderr bytes.Buffer

	r := infra.ExecRunner{Stderr: &stderr}

	out, err := r.Output(t.Context(), infra.Command{Name: "sh", Args: []string{"-c", "pwd; echo err >&2"}, Dir: "/"})
	if err != nil {
		t.Fatalf("Output: %v", err)
	}

	if string(out) != "/\n" || stderr.String() != "err\n" {
		t.Errorf("stdout %q, stderr %q; want the output captured in Dir and stderr passed through", out, stderr.String())
	}
}

func TestExecRunner_OutputFails(t *testing.T) {
	_, err := infra.ExecRunner{}.Output(t.Context(), infra.Command{Name: "sh", Args: []string{"-c", "exit 3"}})

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 3 {
		t.Errorf("Output of a failing command: %v, want exit status 3", err)
	}
}

func TestExecRunner_Run(t *testing.T) {
	var stdout, stderr bytes.Buffer

	r := infra.ExecRunner{Stdin: strings.NewReader("yes\n"), Stdout: &stdout, Stderr: &stderr}
	if err := r.Run(t.Context(), infra.Command{Name: "sh", Args: []string{"-c", "read a; echo got $a; echo e >&2"}}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if stdout.String() != "got yes\n" || stderr.String() != "e\n" {
		t.Errorf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}

func TestExecRunner_NotInstalled(t *testing.T) {
	for name, run := range map[string]func(infra.Command) error{
		"Output": func(c infra.Command) error {
			_, err := infra.ExecRunner{}.Output(t.Context(), c)

			return err
		},
		"Run": func(c infra.Command) error { return infra.ExecRunner{}.Run(t.Context(), c) },
	} {
		err := run(infra.Command{Name: "[[ .ProjectName ]]-no-such-program"})
		if !errors.Is(err, exec.ErrNotFound) || !strings.Contains(err.Error(), "is not installed or not on PATH") {
			t.Errorf("%s of a missing program: %v", name, err)
		}
	}
}

func TestExecRunner_Cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := (infra.ExecRunner{}).Run(ctx, infra.Command{Name: "sh", Args: []string{"-c", "sleep 10"}}); err == nil {
		t.Error("want an error for a cancelled context")
	}
}

func TestCommand_String(t *testing.T) {
	if got, want := (infra.Command{Name: "git", Args: []string{"status", "--short"}}).String(), "git status --short"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
