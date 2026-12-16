package core

import "syscall"

// productVersion is what sw_vers -productVersion prints, without its ~15 ms
// subprocess on every run, how --shell-init at each new shell included.
func productVersion() string {
	v, _ := syscall.Sysctl("kern.osproductversion")
	return v
}
