package runner

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	rawLimit       = 64 << 10
	stderrLimit    = 8 << 10
	lineLimit      = 1 << 20
	maxDiagnostics = 50
	severityError  = "error"
)

var (
	// "kata.go:18:12: msg", "./kata.go:18:12: msg", "    kata_test.go:7: msg".
	messageLine = regexp.MustCompile(`^\s*(\S+\.go):(\d+)(?::(\d+))?: (.*)$`)
	// "\t/work/x/kata.go:12 +0x33" in race and panic traces.
	traceLine = regexp.MustCompile(`^\s+(/\S+\.go):(\d+)(?: \+0x[0-9a-f]+)?$`)
)

type event struct {
	Action string
	Output string
}

// tail keeps the last limit bytes written to it.
type tail struct {
	limit int
	buf   []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	// Trim in batches so that long output is not copied on every write.
	if len(t.buf) > 2*t.limit {
		t.buf = append(t.buf[:0], t.buf[len(t.buf)-t.limit:]...)
	}
	return len(p), nil
}

func (t *tail) String() string {
	return strings.ToValidUTF8(string(t.buf[max(0, len(t.buf)-t.limit):]), "")
}

// collector reads the go test -json stream as it arrives, so that output of any
// size costs bounded memory.
type collector struct {
	dirs    []string // workDir, and its target if it is a symlink
	pending []byte   // an incomplete JSON line
	text    []byte   // an incomplete output line

	raw    tail
	stderr tail

	events                                         int
	buildFailed, timedOut, raced, panicked, failed bool
	panicMessage                                   string
	compile, test, race, panics                    []Diagnostic
}

func newCollector(dir string) *collector {
	dirs := []string{dir}
	if real, err := filepath.EvalSymlinks(dir); err == nil && real != dir {
		dirs = append(dirs, real)
	}
	return &collector{dirs: dirs, raw: tail{limit: rawLimit}, stderr: tail{limit: stderrLimit}}
}

func (c *collector) Write(p []byte) (int, error) {
	c.pending = append(c.pending, p...)
	for {
		i := bytes.IndexByte(c.pending, '\n')
		if i < 0 {
			break
		}
		c.line(c.pending[:i])
		c.pending = c.pending[i+1:]
	}
	if len(c.pending) > lineLimit {
		c.pending = c.pending[:0]
	}
	return len(p), nil
}

func (c *collector) line(b []byte) {
	var e event
	if json.Unmarshal(b, &e) != nil || e.Action == "" {
		return
	}
	c.events++
	switch e.Action {
	case "build-fail":
		c.buildFailed = true
	case "fail":
		c.failed = true
	}
	if e.Output == "" {
		return
	}
	_, _ = c.raw.Write([]byte(e.Output)) // never fails
	// An output line may be split over several events.
	c.text = append(c.text, e.Output...)
	for {
		i := bytes.IndexByte(c.text, '\n')
		if i < 0 {
			break
		}
		c.output(string(c.text[:i]), e.Action == "build-output")
		c.text = c.text[i+1:]
	}
	if len(c.text) > lineLimit {
		c.text = c.text[:0]
	}
}

func (c *collector) flush() {
	if len(c.pending) > 0 {
		c.line(c.pending)
	}
	if len(c.text) > 0 {
		c.output(string(c.text), false)
	}
	c.pending, c.text = nil, nil
}

func (c *collector) output(line string, build bool) {
	switch {
	case strings.HasPrefix(line, "panic: test timed out"):
		c.timedOut = true
	case strings.HasPrefix(line, "panic: ") || strings.HasPrefix(line, "fatal error: "):
		c.panicked, c.panicMessage = true, line
	case strings.HasPrefix(line, "WARNING: DATA RACE"):
		c.raced = true
	// Only the summary line of go test, not any output ending the same way.
	case strings.HasPrefix(line, "FAIL\t") &&
		(strings.HasSuffix(line, "[build failed]") || strings.HasSuffix(line, "[setup failed]")):
		c.buildFailed = true
	}

	if m := messageLine.FindStringSubmatch(line); m != nil {
		d := Diagnostic{File: c.relative(m[1]), Severity: severityError, Message: m[4]}
		d.Line, _ = strconv.Atoi(m[2])
		d.Col, _ = strconv.Atoi(m[3])
		if build {
			add(&c.compile, d)
		} else {
			add(&c.test, d)
		}
		return
	}
	if m := traceLine.FindStringSubmatch(line); m != nil && (c.raced || c.panicked) {
		file := c.relative(m[1])
		if filepath.IsAbs(file) {
			return // the standard library
		}
		d := Diagnostic{File: file, Severity: severityError, Message: "data race"}
		d.Line, _ = strconv.Atoi(m[2])
		if c.raced {
			add(&c.race, d)
		} else {
			d.Message = c.panicMessage
			add(&c.panics, d)
		}
	}
}

func (c *collector) relative(path string) string {
	for _, dir := range c.dirs {
		if rest, ok := strings.CutPrefix(path, dir+string(filepath.Separator)); ok {
			return rest
		}
	}
	return strings.TrimPrefix(path, "./")
}

func add(list *[]Diagnostic, d Diagnostic) {
	if len(*list) < maxDiagnostics && !slices.Contains(*list, d) {
		*list = append(*list, d)
	}
}

// exerciseFirst moves trace lines of test files behind those of the exercise.
func exerciseFirst(list []Diagnostic) []Diagnostic {
	isTest := func(d Diagnostic) int {
		if strings.HasSuffix(d.File, "_test.go") {
			return 1
		}
		return 0
	}
	slices.SortStableFunc(list, func(a, b Diagnostic) int { return isTest(a) - isTest(b) })
	return list
}

// result applies the status priority of docs/hld.md §3.3.
func (c *collector) result(deadlineHit, exitedCleanly bool) Result {
	res := Result{RawOutput: c.raw.String()}
	switch {
	case deadlineHit || c.timedOut:
		res.Status = StatusTimeout
	case c.buildFailed:
		res.Status, res.Diagnostics = StatusCompileError, c.compile
	case c.raced:
		res.Status, res.Diagnostics = StatusTestFail, append(exerciseFirst(c.race), c.test...)
	case c.failed || !exitedCleanly:
		res.Status, res.Diagnostics = StatusTestFail, append(exerciseFirst(c.panics), c.test...)
	default:
		res.Status = StatusPass
	}
	return res
}
