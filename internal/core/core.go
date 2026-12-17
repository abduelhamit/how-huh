// Package core is what How and Huh share: input rules, the Context, the
// user message, the prompts and the error shape. A Backend only receives
// the requests and returns the answers.
package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/huh/v2/spinner"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/term"
)

// Backend is an AI service How and Huh send their requests to. The core
// writes system and user; a nil schema asks for markdown text, a non-nil one
// for JSON matching it.
type Backend interface {
	Ask(ctx context.Context, system, user string, schema map[string]any) (string, error)
}

// Process is what the core sees of the process and the machine, injected so
// tests can drive it.
type Process struct {
	Stdin                          io.Reader
	StdinTTY, StdoutTTY, StderrTTY bool
	Stdout, Stderr                 io.Writer
	Env                            []string // KEY=VALUE, as os.Environ returns it
	OS                             string   // the Context os line, from DetectOS
	Tools                          []string // How's installed tools, from InstalledTools
	// Parent returns the parent process's executable; ParentProcess asks the
	// machine. Only the once-a-machine Shell wrapper offer calls it.
	Parent func() string
	// Dark reports whether the terminal behind a stream has a dark
	// background; DarkBackground asks the terminal. Nil means dark.
	Dark func(io.Writer) bool
}

// OSProcess is this process on this machine, as both mains run it; How's
// main adds Tools and Parent.
func OSProcess() Process {
	return Process{
		Stdin:     os.Stdin,
		StdinTTY:  term.IsTerminal(os.Stdin.Fd()),
		StdoutTTY: term.IsTerminal(os.Stdout.Fd()),
		StderrTTY: term.IsTerminal(os.Stderr.Fd()),
		Stdout:    os.Stdout,
		Stderr:    os.Stderr,
		Env:       os.Environ(),
		OS:        DetectOS(),
		Dark:      DarkBackground,
	}
}

func (p Process) getenv(key string) string {
	for _, kv := range p.Env {
		if k, v, _ := strings.Cut(kv, "="); k == key {
			return v
		}
	}
	return ""
}

// wrapped reports whether How runs under the Shell wrapper.
func (p Process) wrapped() bool { return p.getenv("HOWHUH_WRAPPER") != "" }

// userMessage builds the one user message both Routes send: the Context, with
// any extra lines, then the text wrapped in tag. The shell is the Shell
// wrapper's, which only How gets, else $SHELL's.
func userMessage(p Process, tag, text string, extra ...string) string {
	shell := p.getenv("HOWHUH_WRAPPER")
	if shell == "" {
		shell = p.getenv("SHELL")
		shell = shell[strings.LastIndex(shell, "/")+1:]
	}
	lines := append([]string{"os: " + p.OS, "shell: " + shell, "answer language: " + p.language()}, extra...)
	return tagged("context", strings.Join(lines, "\n")) + "\n" + tagged(tag, text)
}

// tagged wraps text in tag, each on its own line.
func tagged(tag, text string) string {
	return "<" + tag + ">\n" + text + "\n</" + tag + ">"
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

// Refusal is a Backend's error when Claude declined to answer; Text is its
// explanation, if any.
type Refusal struct{ Text string }

func (r *Refusal) Error() string { return strings.TrimSpace("Claude declined to answer. " + r.Text) }

// ErrCutOff is a Backend's error when the answer hit max_tokens; Ask returns
// the partial answer with it.
var ErrCutOff = errors.New("the answer was cut off at max_tokens")

// styled says whether to style output to w: only on a TTY without NO_COLOR.
// It then gives w wrapped to fit the styles to the terminal (TERM=dumb strips
// them).
func styled(p Process, w io.Writer, tty bool) (io.Writer, bool) {
	if !tty || p.getenv("NO_COLOR") != "" {
		return w, false
	}
	return &colorprofile.Writer{Forward: w, Profile: colorprofile.Env(p.Env)}, true
}

// faint is the style of side notes and error details.
var faint = lipgloss.NewStyle().Faint(true)

// say prints the side note s on stderr, faint when styled.
func say(p Process, s string) {
	w, color := styled(p, p.Stderr, p.StderrTTY)
	if color {
		s = faint.Render(s)
	}
	fmt.Fprintln(w, s)
}

// fail prints err in the three-line shape on stderr and returns exit code 1.
// On a TTY without NO_COLOR the prefix is bold red, line 2 dim and the
// `backticked` commands bold.
func fail(p Process, prog string, err error) int {
	var e *Error
	if !errors.As(err, &e) {
		e = &Error{What: "couldn't get an answer from Claude.", Detail: err.Error()}
	}
	w, color := styled(p, p.Stderr, p.StderrTTY)
	style := func(_ lipgloss.Style, s string) string { return s }
	if color {
		style = func(st lipgloss.Style, s string) string { return st.Render(s) }
	}
	bold := lipgloss.NewStyle().Bold(true)
	commands := func(s string) string {
		var b strings.Builder
		parts := strings.Split(s, "`")
		for i, part := range parts {
			switch {
			case i%2 == 0:
				b.WriteString(part)
			case i < len(parts)-1:
				b.WriteString(style(bold, "`"+part+"`"))
			default: // an unclosed backtick
				b.WriteString("`" + part)
			}
		}
		return b.String()
	}

	fmt.Fprintln(w, style(bold.Foreground(lipgloss.Red), prog+":"), commands(e.What))
	if e.Detail != "" {
		// Line by line: lipgloss pads a multi-line block to its widest line.
		for _, line := range strings.Split(e.Detail, "\n") {
			fmt.Fprintln(w, style(faint, "  "+line))
		}
	}
	if e.Next != "" {
		fmt.Fprintln(w, commands(e.Next))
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

// about answers --help or --version as the only argument, and reports
// whether it did.
func about(p Process, prog, usage string, args []string) bool {
	if len(args) != 1 {
		return false
	}
	switch args[0] {
	case "--help":
		fmt.Fprint(p.Stdout, usage)
	case "--version":
		fmt.Fprintln(p.Stdout, prog, Version())
	default:
		return false
	}
	return true
}

// input gets the text by the input rules How and Huh share. An empty text
// means exit with the code.
func input(p Process, prog, usage, title string, args []string) (string, int) {
	text := strings.Join(args, " ")
	switch {
	case len(args) > 0:
	case p.StdinTTY:
		in, err := prompt(p, title)
		if errors.Is(err, huh.ErrUserAborted) {
			return "", 130
		}
		if err != nil {
			return "", fail(p, prog, &Error{What: "couldn't show the prompt.", Detail: err.Error()})
		}
		text = in
	default:
		in, err := io.ReadAll(p.Stdin)
		if err != nil {
			return "", fail(p, prog, &Error{What: "couldn't read the input from stdin.", Detail: err.Error()})
		}
		text = string(in)
	}
	text = strings.TrimSpace(text)
	if text == "" {
		fmt.Fprint(p.Stderr, usage)
		return "", 2
	}
	return text, 0
}

// prompt asks for one line on stderr. Esc and Ctrl-C give huh.ErrUserAborted.
func prompt(p Process, title string) (string, error) {
	var s string
	err := form(p, huh.NewInput().Title(title).Value(&s))
	return s, err
}

// form shows field on stderr. Esc and Ctrl-C give huh.ErrUserAborted.
func form(p Process, field huh.Field) error {
	km := huh.NewDefaultKeyMap()
	km.Quit = key.NewBinding(key.WithKeys("ctrl+c", "esc")) // the default is Ctrl-C only
	return huh.NewForm(huh.NewGroup(field)).
		WithShowHelp(false).WithKeyMap(km).
		// A terminal reports its own size; other writers (tests) need one to draw at all.
		// It must come first: it replaces the form's program options.
		WithProgramOptions(tea.WithWindowSize(80, 24)).
		WithInput(p.Stdin).WithOutput(p.Stderr).
		Run()
}
