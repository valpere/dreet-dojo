package runner

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const testFile = `package kata

import "testing"

func TestF(t *testing.T) {
	if got := F(); got != 1 {
		t.Fatalf("F() = %d, want 1", got)
	}
}
`

func workDir(t *testing.T, code string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod": "module kata\n\ngo 1.26\n", "kata.go": code, "kata_test.go": testFile,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func check(t *testing.T, code string) Result {
	t.Helper()
	res, err := NewGoRunner().Check(context.Background(), workDir(t, code))
	if err != nil {
		t.Fatal(err)
	}
	if res.Duration <= 0 {
		t.Error("no duration")
	}
	return res
}

func TestCheckStatuses(t *testing.T) {
	tests := []struct {
		name, code string
		status     Status
		file       string // of the first diagnostic; "" means none expected
		line, col  int
		message    string
	}{
		{"pass", "package kata\nfunc F() int { return 1 }\n", StatusPass, "", 0, 0, ""},
		{"fail", "package kata\nfunc F() int { return 2 }\n", StatusTestFail, "kata_test.go", 7, 0, "F() = 2, want 1"},
		{"type error", "package kata\nfunc F() int { x := 1; return 1 }\n", StatusCompileError, "kata.go", 2, 16, "declared and not used"},
		{"syntax error", "package kata\nfunc F() int { return\n", StatusCompileError, "kata.go", 3, 1, "syntax error"},
		{"empty file", "\n", StatusCompileError, "kata.go", 1, 2, "expected 'package'"},
		{"unknown import", "package kata\nimport \"github.com/x/y\"\nfunc F() int { return y.Z }\n", StatusCompileError, "kata.go", 2, 8, "github.com/x/y"},
		{"vet", "package kata\nimport \"fmt\"\nfunc F() int { fmt.Printf(\"%d\", \"a\"); return 1 }\n", StatusCompileError, "kata.go", 3, 0, "Printf"},
		{"race", "package kata\nfunc F() int {\n\tx, done := 0, make(chan bool)\n\tgo func() { x++; done <- true }()\n\tx++\n\t<-done\n\treturn 1\n}\n", StatusTestFail, "kata.go", 0, 0, "data race"},
		{"panic", "package kata\nfunc F() int {\n\tvar m map[int]int\n\tm[1] = 1\n\treturn 1\n}\n", StatusTestFail, "kata.go", 4, 0, "panic"},
		{"printed build marker", "package kata\nimport \"fmt\"\nfunc F() int { fmt.Println(\"x [build failed]\"); return 2 }\n", StatusTestFail, "kata_test.go", 7, 0, "F() = 2"},
		{"loop", "package kata\nfunc F() int {\n\tfor {\n\t}\n}\n", StatusTimeout, "", 0, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := check(t, tt.code)
			if res.Status != tt.status {
				t.Fatalf("status = %s, want %s\n%s", res.Status, tt.status, res.RawOutput)
			}
			if tt.file == "" {
				if len(res.Diagnostics) != 0 {
					t.Fatalf("diagnostics = %+v", res.Diagnostics)
				}
				return
			}
			if len(res.Diagnostics) == 0 {
				t.Fatalf("no diagnostics\n%s", res.RawOutput)
			}
			d := res.Diagnostics[0]
			if d.File != tt.file || (tt.line != 0 && d.Line != tt.line) || d.Line == 0 ||
				(tt.col != 0 && d.Col != tt.col) || d.Severity != "error" || !strings.Contains(d.Message, tt.message) {
				t.Fatalf("diagnostic = %+v\n%s", d, res.RawOutput)
			}
		})
	}
}

func TestCheckKeepsTailOfHugeOutput(t *testing.T) {
	res := check(t, "package kata\nimport \"fmt\"\nfunc F() int {\n\tfor i := range 20000 {\n\t\tfmt.Println(\"line\", i)\n\t}\n\treturn 2\n}\n")
	if res.Status != StatusTestFail || len(res.RawOutput) > 64<<10 || !strings.Contains(res.RawOutput, "line 19999") {
		t.Fatalf("status=%s len=%d", res.Status, len(res.RawOutput))
	}
}

// REQ-FR-10: a child of the test process must not outlive the check, whether
// go test ends the run itself or the deadline does.
func TestCheckKillsDescendants(t *testing.T) {
	spawn := func(pidFile, after string) string {
		return `package kata

import (
	"fmt"
	"os"
	"os/exec"
)

func F() int {
	cmd := exec.Command("sleep", "60")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		panic(err)
	}
	if err := os.WriteFile(` + strconv.Quote(pidFile) + `, []byte(fmt.Sprint(cmd.Process.Pid)), 0o600); err != nil {
		panic(err)
	}
	` + after + `
}
`
	}
	tests := []struct {
		name, after string
		timeout     time.Duration
	}{
		{"returns", "return 1", 15 * time.Second},
		{"test timeout", "for {\n\t}", 15 * time.Second},
		{"deadline", "for {\n\t}", 3 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pidFile := filepath.Join(t.TempDir(), "pid")
			r := NewGoRunner()
			r.timeout = tt.timeout
			start := time.Now()
			if _, err := r.Check(context.Background(), workDir(t, spawn(pidFile, tt.after))); err != nil {
				t.Fatal(err)
			}
			if took := time.Since(start); took > 25*time.Second {
				t.Errorf("Check took %s", took)
			}
			raw, err := os.ReadFile(pidFile)
			if err != nil {
				t.Skipf("child not started before the deadline: %v", err)
			}
			pid, _ := strconv.Atoi(string(raw))
			for deadline := time.Now().Add(2 * time.Second); alive(pid); time.Sleep(10 * time.Millisecond) {
				if time.Now().After(deadline) {
					_ = syscall.Kill(pid, syscall.SIGKILL)
					t.Fatalf("process %d survived", pid)
				}
			}
		})
	}
}

// alive treats a zombie, which holds nothing but its pid, as dead.
func alive(pid int) bool {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return false
	}
	_, rest, _ := strings.Cut(string(b), ") ")
	return !strings.HasPrefix(rest, "Z")
}

func TestCheckInfrastructureErrors(t *testing.T) {
	if _, err := NewGoRunner().Check(context.Background(), filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("missing work dir")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := NewGoRunner().Check(ctx, workDir(t, "package kata\n")); err == nil {
		t.Error("cancelled context")
	}
}

func TestDefaultRegistry(t *testing.T) {
	reg, err := NewDefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	r, ok := reg.Get("go")
	if !ok || r.Lang() != "go" || len(reg.Langs()) != 1 || reg.Langs()[0] != "go" {
		t.Fatalf("registry: %v %v", ok, reg.Langs())
	}
	if _, ok := reg.Get("cobol"); ok {
		t.Fatal("unknown language")
	}
}
