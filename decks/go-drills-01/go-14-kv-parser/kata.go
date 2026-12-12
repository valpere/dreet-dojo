package kata

import (
	"bufio"
	"io"
	"strings"
)

// Parse reads key=value lines.
func Parse(r io.Reader) (map[string]string, error) {
	out := map[string]string{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// TODO: skip blanks and comments, split, reject lines without '='.
		_ = line
	}
	// TODO: report read errors.
	return out, nil
}
