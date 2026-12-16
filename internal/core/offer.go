package core

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"
)

// offerWrapper offers once to set up the Shell wrapper for the target shell,
// unless it's already active, and writes the line that loads it on yes.
func offerWrapper(p Process) {
	home := p.getenv("HOME")
	if p.getenv("HOWHUH_WRAPPER") != "" || !filepath.IsAbs(home) { // else the files would land in the cwd
		return
	}
	// xdg is the XDG base directory in key, or fallback under home; a relative
	// one is invalid, as the XDG spec says.
	xdg := func(key, fallback string) string {
		if dir := p.getenv(key); filepath.IsAbs(dir) {
			return dir
		}
		return filepath.Join(home, fallback)
	}
	state := filepath.Join(xdg("XDG_STATE_HOME", ".local/state"), "how-huh")
	marker := filepath.Join(state, "wrapper-offered")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	shell, bin := targetShell(p)
	line := `command -v how >/dev/null && eval "$(how --shell-init ` + shell + `)"  # how-huh shell wrapper`
	var file string
	switch shell {
	case "zsh":
		file = filepath.Join(cmp.Or(p.getenv("ZDOTDIR"), home), ".zshrc")
	case "bash":
		// bash before 4.4 gets no wrapper: ask bash whether the wrapper code defines one.
		code, _ := wrappers.ReadFile("wrapper/bash")
		check := exec.Command(bin, "-c", string(code)+"\ndeclare -F how >/dev/null")
		check.Env = p.Env
		if check.Run() != nil {
			return
		}
		file = filepath.Join(home, ".bashrc")
	case "fish":
		file = filepath.Join(xdg("XDG_CONFIG_HOME", ".config"), "fish", "conf.d", "how-huh.fish")
		line = "command -q how; and how --shell-init fish | source"
	default:
		return
	}
	// Before asking: once shown, never again, whatever the answer. A failed
	// write is ignored; at worst How asks once more.
	if os.MkdirAll(state, 0o755) == nil {
		os.WriteFile(marker, nil, 0o644)
	}
	skipped := "Skipped. To add it later, put `" + line + "` in `" + file + "`."
	answer, err := prompt(p, "Set up the shell wrapper, to put commands on your prompt? [Y/n]")
	if answer = strings.ToLower(strings.TrimSpace(answer)); err != nil || answer != "" && answer != "y" && answer != "yes" {
		say(p, lipgloss.NewStyle().Faint(true), skipped)
		return
	}
	if err := writeLine(file, line, shell == "fish"); err != nil {
		fail(p, "how", &Error{What: "couldn't set up the shell wrapper.", Detail: err.Error(), Next: skipped})
		return
	}
	say(p, lipgloss.NewStyle(), "Added `"+line+"` to `"+file+"`.")
	say(p, lipgloss.NewStyle(), "Open a new shell (or source the file) to use it. To remove it, delete that line.")
}

// targetShell names the shell the wrapper is for, and its binary: the parent
// process if it's zsh, bash or fish, else $SHELL if it is; "" for none.
func targetShell(p Process) (name, bin string) {
	for _, bin := range []string{strings.TrimPrefix(p.Parent, "-"), p.getenv("SHELL")} {
		if bin == "bash" { // by name only, as a login shell shows: PATH's bash may be another version
			if bin = p.getenv("SHELL"); filepath.Base(bin) != "bash" {
				return "", ""
			}
		}
		if name := filepath.Base(bin); name == "zsh" || name == "bash" || name == "fish" {
			return name, bin
		}
	}
	return "", ""
}

// writeLine appends line to file, or makes it the whole file (fish's own
// conf.d file), creating the file and its directory as needed.
func writeLine(file, line string, whole bool) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	flag, text := os.O_WRONLY|os.O_CREATE|os.O_APPEND, "\n"+line+"\n" // the rc file may not end in a newline
	if whole {
		flag, text = os.O_WRONLY|os.O_CREATE|os.O_TRUNC, line+"\n"
	}
	f, err := os.OpenFile(file, flag, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
