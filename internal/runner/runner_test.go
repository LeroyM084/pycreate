package runner

import (
	"bytes"
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRunDryRun(t *testing.T) {
	var buf bytes.Buffer
	r := Runner{Dir: "/tmp", DryRun: true, Out: &buf}
	res, err := r.Run(context.Background(), "echo", "hello")
	if err != nil {
		t.Fatalf("dry-run should not error: %v", err)
	}
	if res.Stdout != "" || res.Stderr != "" {
		t.Errorf("dry-run result should be empty, got %+v", res)
	}
	if !strings.Contains(buf.String(), "[dry-run]") {
		t.Errorf("dry-run should log invocation, got %q", buf.String())
	}
}

func TestRunBinaryNotFound(t *testing.T) {
	r := Runner{}
	_, err := r.Run(context.Background(), "this-binary-does-not-exist-12345")
	if err == nil {
		t.Fatal("expected error for missing binary")
	}
	if !errors.Is(err, ErrBinaryNotFound) {
		t.Errorf("error = %v, want ErrBinaryNotFound", err)
	}
}

func TestRunSuccess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("relies on POSIX echo")
	}
	r := Runner{}
	res, err := r.Run(context.Background(), "echo", "ok")
	if err != nil {
		t.Fatalf("echo should succeed: %v", err)
	}
	if !strings.Contains(res.Stdout, "ok") {
		t.Errorf("stdout = %q, want it to contain 'ok'", res.Stdout)
	}
}

func TestRunFailureCaptureStderr(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("relies on POSIX sh")
	}
	r := Runner{}
	_, err := r.Run(context.Background(), "sh", "-c", "echo boom >&2; exit 2")
	if err == nil {
		t.Fatal("expected non-zero exit")
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error should expose captured stderr, got %v", err)
	}
}

func TestRunContextCancel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("relies on POSIX sleep")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	r := Runner{}
	_, err := r.Run(ctx, "sleep", "5")
	if err == nil {
		t.Fatal("expected cancellation error")
	}
}
