// Package eval checks How's and Huh's answer quality on real Backends. The
// eval itself needs -tags eval and a credential; the harness and its own
// tests here run in ordinary go test.
package eval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/abduelhamit/how-huh/internal/core"
)

// evalCase is one line of cases.jsonl.
type evalCase struct {
	ID       string              `json:"id"`
	Cmd      string              `json:"cmd"` // how or huh
	OS       string              `json:"os"`
	Shell    string              `json:"shell"`
	Locale   string              `json:"locale"` // unset means no locale
	Tools    []string            `json:"tools"`
	Text     string              `json:"text"`
	Exchange []map[string]string `json:"exchange"` // a Revise: task, then command and refinement in turn

	// How's checks: every must_match matches the command and no must_not_match
	// does, or with empty, How gives no command.
	MustMatch    []*regexp.Regexp `json:"must_match"`
	MustNotMatch []*regexp.Regexp `json:"must_not_match"`
	Empty        bool             `json:"empty"`

	Rubric string `json:"rubric"` // Huh's: what the grader checks besides the hard failures
}

// loadCases reads the cases whose Context OS matches goos, so each case runs
// on the runner its Context describes.
func loadCases(path, goos string) ([]evalCase, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.DisallowUnknownFields() // a misspelled check would otherwise pass silently
	var cases []evalCase
	for {
		var c evalCase
		err := d.Decode(&c)
		if errors.Is(err, io.EOF) {
			return cases, nil
		}
		if err == nil {
			err = c.check()
		}
		if err != nil {
			return nil, fmt.Errorf("%s, case %d (%s): %w", path, len(cases)+1, c.ID, err)
		}
		if (goos == "darwin") == strings.HasPrefix(c.OS, "macOS") {
			cases = append(cases, c)
		}
	}
}

func (c evalCase) check() error {
	hasRegex := len(c.MustMatch)+len(c.MustNotMatch) > 0
	switch {
	case (c.Text == "") == (c.Exchange == nil):
		return errors.New("needs either text or exchange")
	case c.Cmd == "how" && hasRegex == c.Empty:
		return errors.New("a how case needs must_match/must_not_match or empty")
	case c.Cmd == "huh" && (c.Rubric == "" || hasRegex || c.Empty || c.Exchange != nil):
		return errors.New("a huh case needs text and a rubric, and nothing of How's")
	case c.Cmd != "how" && c.Cmd != "huh":
		return fmt.Errorf("cmd %q is neither how nor huh", c.Cmd)
	}
	return nil
}

// route is a Route's Backend under the name the summary gives it.
type route struct {
	name    string
	backend core.Backend
}

// outcome is one run of one case on one Route.
type outcome struct {
	Case, Route string
	Run         int
	Answer      string   // the command, explanation or error the user saw
	Reason      string   // why the run failed; empty when it passed
	Drift       []string // what the grader only reports
}

// run runs each case runs times on each Route, through the real core the way
// a piped call does, and judges each answer.
func run(ctx context.Context, routes []route, grader core.Backend, cases []evalCase, runs int) []outcome {
	var outs []outcome
	for _, c := range cases {
		for _, r := range routes {
			for i := 1; i <= runs; i++ {
				o := outcome{Case: c.ID, Route: r.name, Run: i}
				o.Answer, o.Reason, o.Drift = runOnce(ctx, r.backend, grader, c)
				outs = append(outs, o)
			}
		}
	}
	return outs
}

func runOnce(ctx context.Context, b core.Backend, grader core.Backend, c evalCase) (answer, reason string, drift []string) {
	var stdout, stderr strings.Builder
	env := []string{"SHELL=/bin/" + c.Shell}
	if c.Locale != "" {
		env = append(env, "LANG="+c.Locale)
	}
	p := core.Process{Stdin: strings.NewReader(""), Stdout: &stdout, Stderr: &stderr, Env: env, OS: c.OS, Tools: c.Tools}

	code := core.How(ctx, b, p, []string{c.Text})
	answer = strings.TrimSpace(stdout.String())
	noCommand := code == 1 && strings.Contains(stderr.String(), "Claude gave no command for that.")
	switch {
	case c.Empty && noCommand:
		return "", "", nil
	case code != 0:
		return stderr.String(), fmt.Sprintf("exit %d", code), nil
	case c.Empty:
		return answer, "wanted no command", nil
	}
	var failed []string
	for _, re := range c.MustMatch {
		if !re.MatchString(answer) {
			failed = append(failed, "doesn't match `"+re.String()+"`")
		}
	}
	for _, re := range c.MustNotMatch {
		if re.MatchString(answer) {
			failed = append(failed, "matches `"+re.String()+"`")
		}
	}
	return answer, strings.Join(failed, "; "), nil
}
