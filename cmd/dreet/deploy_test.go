package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type service struct {
	Build       string   `yaml:"build"`
	Image       string   `yaml:"image"`
	Ports       []string `yaml:"ports"`
	User        string   `yaml:"user"`
	ReadOnly    bool     `yaml:"read_only"`
	CapDrop     []string `yaml:"cap_drop"`
	SecurityOpt []string `yaml:"security_opt"`
	MemLimit    string   `yaml:"mem_limit"`
	PidsLimit   int      `yaml:"pids_limit"`
	CPUs        float64  `yaml:"cpus"`
	Volumes     []string `yaml:"volumes"`
	Tmpfs       []string `yaml:"tmpfs"`
}

// REQ-NFR-03 and docs/architecture.md §5: the hardening must not erode.
func TestComposeHardening(t *testing.T) {
	var file struct {
		Services map[string]service `yaml:"services"`
		Volumes  map[string]any     `yaml:"volumes"`
	}
	decodeStrict(t, "../../docker-compose.yml", &file)
	s := file.Services["dreet"]
	if !slices.Equal(s.Ports, []string{"127.0.0.1:8787:8787"}) || s.User != "10001" || !s.ReadOnly ||
		!slices.Equal(s.CapDrop, []string{"ALL"}) || !slices.Contains(s.SecurityOpt, "no-new-privileges:true") ||
		s.MemLimit != "1g" || s.PidsLimit != 128 || s.CPUs != 2 {
		t.Errorf("hardening: %+v", s)
	}
	for _, v := range []string{"dreet-data:/data", "dreet-gocache:/var/cache/go-build", "./decks:/app/decks:ro"} {
		if !slices.Contains(s.Volumes, v) {
			t.Errorf("volume %s missing", v)
		}
	}
	// /tmp runs the test binaries, so it needs exec; Docker defaults to noexec.
	if !slices.ContainsFunc(s.Tmpfs, func(m string) bool { return strings.HasPrefix(m, "/tmp:exec,") }) ||
		!slices.ContainsFunc(s.Tmpfs, func(m string) bool { return strings.HasPrefix(m, "/work:") }) {
		t.Errorf("tmpfs: %v", s.Tmpfs)
	}
}

// decodeStrict rejects keys the target does not name, so privileged, cap_add,
// network_mode and the like cannot appear unnoticed.
func decodeStrict(t *testing.T, path string, v any) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	dec := yaml.NewDecoder(f)
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// The mock override may change the command and nothing else.
func TestMockOverrideOnlyChangesCommand(t *testing.T) {
	var file struct {
		Services map[string]struct {
			Command []string `yaml:"command"`
		} `yaml:"services"`
	}
	decodeStrict(t, "../../docker-compose.mock.yml", &file)
	if !slices.Contains(file.Services["dreet"].Command, "--mock") {
		t.Errorf("command: %v", file.Services["dreet"].Command)
	}
}

// REQ-CON-02: every stage is Debian based; node only builds the frontend.
func TestImageIsDebian(t *testing.T) {
	raw, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	allowed := []string{"node:22-slim", "golang:1.26-bookworm"}
	for line := range strings.Lines(string(raw)) {
		if f := strings.Fields(line); len(f) > 1 && f[0] == "FROM" && !slices.Contains(allowed, f[1]) {
			t.Errorf("base image not allowed: %s", f[1])
		}
	}
}
