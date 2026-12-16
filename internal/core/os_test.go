package core

import (
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

func TestMacOSVersionIsSwVers(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	want, err := exec.Command("sw_vers", "-productVersion").Output()
	if got := productVersion(); err != nil || got != strings.TrimSpace(string(want)) {
		t.Errorf("productVersion() = %q, sw_vers says %q, %v", got, want, err)
	}
}

func TestLinuxOSComesFromOSRelease(t *testing.T) {
	tests := map[string]string{
		"NAME=\"Ubuntu\"\nVERSION=\"24.04 LTS (Noble Numbat)\"\nID=ubuntu\nVERSION_ID=\"24.04\"\n": "Ubuntu 24.04 (Linux)",
		"NAME='Fedora Linux'\nVERSION_ID=41\n":                                                     "Fedora Linux 41 (Linux)",
		"NAME=\"Arch Linux\"\nBUILD_ID=rolling\n":                                                  "Arch Linux (Linux)",
		"": "Linux",
	}
	for release, want := range tests {
		if got := linuxOS([]byte(release)); got != want {
			t.Errorf("linuxOS(%q) = %q, want %q", release, got, want)
		}
	}
}
