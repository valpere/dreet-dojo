package main

import (
	"os"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type service struct {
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
	raw, err := os.ReadFile("../../docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Services map[string]service `yaml:"services"`
	}
	if err := yaml.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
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

func TestImageIsDebian(t *testing.T) {
	raw, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(raw)) {
		if strings.HasPrefix(line, "FROM golang:") && (strings.Contains(line, "alpine") || !strings.HasPrefix(line, "FROM golang:1.26-bookworm")) {
			t.Errorf("REQ-CON-02: %s", line)
		}
	}
}
