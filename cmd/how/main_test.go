package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// The release workflow and the Homebrew formula set the version with this
// ldflag; this guards the package path they name.
func TestVersionFromLdflags(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "how")
	build := exec.Command("go", "build", "-o", bin,
		"-ldflags", "-X github.com/abduelhamit/how-huh/internal/core.version=v1.2.3", ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil || string(out) != "how v1.2.3\n" {
		t.Errorf("how --version = %q, %v; want %q", out, err, "how v1.2.3\n")
	}
}
