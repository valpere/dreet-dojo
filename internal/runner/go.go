package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

const (
	testTimeout = "-timeout=5s"
	// deadline covers the tests plus compilation with -race.
	deadline = 15 * time.Second
	// pipeGrace bounds the wait for a descendant that keeps the output open.
	pipeGrace = time.Second
)

// GoRunner checks Go code with "go test -race".
type GoRunner struct {
	timeout time.Duration
}

// NewGoRunner returns a runner with the 15 s overall deadline.
func NewGoRunner() *GoRunner { return &GoRunner{timeout: deadline} }

// Lang is "go".
func (*GoRunner) Lang() string { return "go" }

// Check runs the tests of workDir in their own process group, which is killed
// when the check ends.
func (g *GoRunner) Check(ctx context.Context, workDir string) (Result, error) {
	dir, err := filepath.Abs(workDir)
	if err != nil {
		return Result{}, err
	}
	runCtx, cancel := context.WithTimeout(ctx, g.timeout)
	defer cancel()

	out := newCollector(dir)
	cmd := exec.CommandContext(runCtx, "go", "test", "-race", "-json", "-count=1", testTimeout, "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"CGO_ENABLED=1", "GOPROXY=off", "GOTOOLCHAIN=local", "GORACE=atexit_sleep_ms=0")
	cmd.Stdout = out
	cmd.Stderr = &out.stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return killGroup(cmd) }
	cmd.WaitDelay = pipeGrace

	start := time.Now()
	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("start go test: %w", err)
	}
	waitErr := cmd.Wait()
	// go test -timeout ends the test binary by itself and leaves its children.
	if err := killGroup(cmd); err != nil {
		return Result{}, fmt.Errorf("kill process group: %w", err)
	}
	took := time.Since(start)

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	var exit *exec.ExitError
	if waitErr != nil && !errors.As(waitErr, &exit) && !errors.Is(waitErr, exec.ErrWaitDelay) && runCtx.Err() == nil {
		return Result{}, fmt.Errorf("go test: %w", waitErr)
	}
	out.flush()
	timedOut := errors.Is(runCtx.Err(), context.DeadlineExceeded)
	if out.events == 0 && !timedOut {
		return Result{}, fmt.Errorf("go test produced no events: %v: %s", waitErr, out.stderr.String())
	}
	res := out.result(timedOut, cmd.ProcessState != nil && cmd.ProcessState.Success())
	res.Duration = took
	return res, nil
}

// killGroup signals the whole group; an already empty group is not an error.
func killGroup(cmd *exec.Cmd) error {
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
