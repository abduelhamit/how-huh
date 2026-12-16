package core

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// DetectOS returns the Context os line: "macOS 15.5", or on Linux the distro
// and version from /etc/os-release, such as "Ubuntu 24.04 (Linux)".
func DetectOS() string {
	switch runtime.GOOS {
	case "darwin":
		v, _ := exec.Command("sw_vers", "-productVersion").Output()
		return strings.TrimSpace("macOS " + string(v))
	case "linux":
		release, _ := os.ReadFile("/etc/os-release")
		return linuxOS(release)
	}
	return runtime.GOOS
}

func linuxOS(release []byte) string {
	var name, version string
	for _, line := range strings.Split(string(release), "\n") {
		k, v, _ := strings.Cut(line, "=")
		v = strings.Trim(v, `"'`)
		switch k {
		case "NAME":
			name = v
		case "VERSION_ID":
			version = v
		}
	}
	if name == "" {
		return "Linux"
	}
	return strings.TrimSpace(name+" "+version) + " (Linux)"
}

// ParentProcess returns the parent process's executable as a path, or as a
// name such as "-zsh" for a login shell; "" when it can't tell.
func ParentProcess() string {
	ppid := os.Getppid()
	if exe, err := os.Readlink(fmt.Sprintf("/proc/%d/exe", ppid)); err == nil { // Linux
		return exe
	}
	out, _ := exec.Command("ps", "-o", "comm=", "-p", strconv.Itoa(ppid)).Output()
	return strings.TrimSpace(string(out))
}
