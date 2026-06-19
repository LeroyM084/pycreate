// Package runner executes external commands (uv, git) with a uniform error
// surface and dry-run support.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
)

// ErrBinaryNotFound is returned when an executable is not found in PATH.
var ErrBinaryNotFound = errors.New("binary not found in PATH")

// Runner executes external commands inside Dir.
//
// When DryRun is true, commands are not executed; their invocation is written
// to Out instead and a zero-value Result is returned.
type Runner struct {
	Dir    string
	DryRun bool
	Out    io.Writer
}

// Result captures captured streams of a finished command.
type Result struct {
	Stdout string
	Stderr string
}

// Run executes name with args, honoring the runner's directory and dry-run
// settings. The provided context controls cancellation and timeout.
//
// The returned error wraps the underlying *exec.ExitError and the captured
// stderr; sensitive arguments must not be passed in args.
func (r Runner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	if r.DryRun {
		if r.Out != nil {
			fmt.Fprintf(r.Out, "[dry-run] %s %v (in %s)\n", name, args, r.Dir)
		}
		return Result{}, nil
	}
	if _, err := exec.LookPath(name); err != nil {
		return Result{}, fmt.Errorf("%w: %s", ErrBinaryNotFound, name)
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = r.Dir
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return Result{Stdout: out.String(), Stderr: errb.String()},
			fmt.Errorf("%s failed: %w (stderr: %s)", name, err, errb.String())
	}
	return Result{Stdout: out.String(), Stderr: errb.String()}, nil
}
