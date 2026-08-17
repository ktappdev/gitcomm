package app

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestRunSelfUpdateSuccess(t *testing.T) {
	oldExec := execCommand
	t.Cleanup(func() { execCommand = oldExec })

	execCommand = func(name string, args ...string) *exec.Cmd {
		if name != "go" {
			t.Fatalf("unexpected command: %s", name)
		}
		if len(args) != 3 || args[0] != "install" || args[1] != updateModule || args[2] != updateModuleGitc {
			t.Fatalf("unexpected args: %v", args)
		}
		return exec.Command("sh", "-c", "exit 0")
	}

	if err := runSelfUpdate(); err != nil {
		t.Fatalf("runSelfUpdate() error = %v", err)
	}
}

func TestRunSelfUpdateGoMissing(t *testing.T) {
	oldExec := execCommand
	t.Cleanup(func() { execCommand = oldExec })

	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("/definitely-missing-go-binary")
	}

	err := runSelfUpdate()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "Go is not installed") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunSelfUpdateCommandFailureIncludesOutput(t *testing.T) {
	oldExec := execCommand
	t.Cleanup(func() { execCommand = oldExec })

	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo 'network failure' 1>&2; exit 1")
	}

	err := runSelfUpdate()
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "network failure") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestErrorsIsExecNotFound(t *testing.T) {
	err := &exec.Error{Name: "go", Err: exec.ErrNotFound}
	if !errorsIsExecNotFound(err) {
		t.Fatal("expected exec.ErrNotFound to be detected")
	}
	if errorsIsExecNotFound(errors.New("other")) {
		t.Fatal("did not expect generic error to match")
	}
}

func TestHelpTextIncludesUpdateCommand(t *testing.T) {
	help := helpText()
	for _, want := range []string{
		"gitcomm update",
		"go install github.com/ktappdev/gitcomm@latest",
		"Only works for Go-installed copies of GitComm and requires `go` on PATH",
		"-m",
		"gitc -sa=false -ap=false",
	} {
		if !strings.Contains(help, want) {
			t.Fatalf("help text missing %q\n%s", want, help)
		}
	}
}

func TestPrependHeading(t *testing.T) {
	got := prependHeading("fix: broken parser", "Analyze changes and fix the parser.")
	want := "fix: broken parser\n\nAnalyze changes and fix the parser."
	if got != want {
		t.Fatalf("prependHeading() = %q, want %q", got, want)
	}
}

func TestPrependHeadingEmpty(t *testing.T) {
	msg := "Analyze changes and fix the parser."
	for _, heading := range []string{"", "   ", "\n\t"} {
		if got := prependHeading(heading, msg); got != msg {
			t.Fatalf("prependHeading(%q) = %q, want message unchanged", heading, got)
		}
	}
}
