// Package core is what How and Huh share: input rules, the Context, the
// user message, the prompts and the error shape. Backends only transport.
package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/huh/v2/spinner"
)

// Backend is an AI service How and Huh send their requests to. The core
// writes system and user; a nil schema asks for markdown text, a non-nil one
// for JSON matching it. A refusal returns ErrRefused and a max_tokens cutoff
// ErrCutOff, each with the model's text so far, if any.
type Backend interface {
	Ask(ctx context.Context, system, user string, schema map[string]any) (string, error)
}

var (
	ErrRefused = errors.New("refusal")
	ErrCutOff  = errors.New("cut off at max_tokens")
)

// Process is what the core sees of the process and the machine, injected so
// tests can drive it.
type Process struct {
	Stdin                          io.Reader
	StdinTTY, StdoutTTY, StderrTTY bool
	Stdout, Stderr                 io.Writer
	Env                            []string // KEY=VALUE, as os.Environ returns it
	OS                             string   // the Context os line, from DetectOS
	// Dark reports whether the terminal behind a stream has a dark
	// background; DarkBackground asks the terminal. Nil means dark.
	Dark func(io.Writer) bool
}

func (p Process) getenv(key string) string {
	for _, kv := range p.Env {
		if k, v, _ := strings.Cut(kv, "="); k == key {
			return v
		}
	}
	return ""
}

// userMessage builds the one user message both Routes send: the Context, then
// the text wrapped in tag.
func userMessage(p Process, tag, text string) string {
	shell := p.getenv("SHELL")
	shell = shell[strings.LastIndex(shell, "/")+1:]
	return "<context>\nos: " + p.OS + "\nshell: " + shell + "\nanswer language: " + p.language() + "\n</context>\n" +
		"<" + tag + ">\n" + text + "\n</" + tag + ">"
}

// language is the language part of the first non-empty locale variable
// (de_DE.UTF-8 gives de), or en when there's none, C or POSIX.
func (p Process) language() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := p.getenv(key); v != "" {
			lang, _, _ := strings.Cut(v, "_")
			lang, _, _ = strings.Cut(lang, ".")
			if lang == "C" || lang == "POSIX" {
				break
			}
			return lang
		}
	}
	return "en"
}

// ask calls b.Ask, with a spinner on stderr while it waits when stderr is a
// TTY. Ctrl-C there cancels the request and gives tea.ErrInterrupted.
func ask(ctx context.Context, b Backend, p Process, system, user string, schema map[string]any) (string, error) {
	if !p.StderrTTY {
		return b.Ask(ctx, system, user, schema)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()   // the spinner's Ctrl-C ends the spinner, not the request
	var in io.Reader // Ctrl-C comes as SIGINT; a nil input also keeps bubbletea from opening /dev/tty
	if p.StdinTTY {
		in = p.Stdin // Ctrl-C comes as a key
	}
	var answer string
	var err error
	spinErr := spinner.New().Title("Asking Claude…").Context(ctx).WithOutput(p.Stderr).WithInput(in).
		ActionWithErr(func(ctx context.Context) error {
			answer, err = b.Ask(ctx, system, user, schema) // a cut-off answer comes with an error
			return nil
		}).Run()
	if spinErr != nil {
		return "", spinErr
	}
	return answer, err
}

// Error is a failure as the user sees it: what failed, the underlying error
// verbatim, and the next step. Backends return it so line 1 can name the Route.
type Error struct {
	What   string // line 1, after the "how:" or "huh:" prefix
	Detail string // line 2, indented; may be empty
	Next   string // line 3; may be empty
}

func (e *Error) Error() string { return e.What + " " + e.Detail }

// fail prints err in the three-line shape on stderr and returns exit code 1.
func fail(p Process, prog string, err error) int {
	var e *Error
	if !errors.As(err, &e) {
		e = &Error{What: "couldn't get an answer from Claude.", Detail: err.Error()}
	}
	fmt.Fprintf(p.Stderr, "%s: %s\n", prog, e.What)
	if e.Detail != "" {
		fmt.Fprintf(p.Stderr, "  %s\n", strings.ReplaceAll(e.Detail, "\n", "\n  "))
	}
	if e.Next != "" {
		fmt.Fprintln(p.Stderr, e.Next)
	}
	return 1
}

// version is set by release builds without git metadata:
// -ldflags "-X github.com/abduelhamit/how-huh/internal/core.version=v0.1.0"
var version string

// Version is the one version both binaries share.
func Version() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		return bi.Main.Version
	}
	return "(devel)"
}

// prompt asks for one line on stderr. Esc and Ctrl-C give huh.ErrUserAborted.
func prompt(p Process, title string) (string, error) {
	var s string
	km := huh.NewDefaultKeyMap()
	km.Quit = key.NewBinding(key.WithKeys("ctrl+c", "esc")) // the default is Ctrl-C only
	err := huh.NewForm(huh.NewGroup(huh.NewInput().Title(title).Value(&s))).
		WithShowHelp(false).WithKeyMap(km).
		// A terminal reports its own size; other writers (tests) need one to draw at all.
		// It must come first: it replaces the form's program options.
		WithProgramOptions(tea.WithWindowSize(80, 24)).
		WithInput(p.Stdin).WithOutput(p.Stderr).
		Run()
	return s, err
}
