//go:build eval

package eval

import (
	"errors"
	"os"
	"runtime"
	"testing"

	"github.com/abduelhamit/how-huh/internal/claude"
)

// graderModel is pinned, so a new Sonnet can't move the bar unnoticed; its
// effort is pinned too, at low, away from the HOWHUH_EFFORT under test.
const graderModel = "claude-sonnet-5-5"

// TestEval runs this runner's cases 3 times on each real Route, bypassing
// Route selection, and writes the summary to the GitHub job summary.
func TestEval(t *testing.T) {
	cases, err := loadCases("cases.jsonl", runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	// claude authenticates with the same ANTHROPIC_API_KEY.
	model, effort := os.Getenv("HOWHUH_MODEL"), os.Getenv("HOWHUH_EFFORT")
	routes := []route{{"API Route", claude.NewAPI(model, effort)}, {"Claude Code Route", claude.NewCode(model, effort)}}
	grader := claude.NewAPI(graderModel, "low")
	t.Setenv("SHELL", os.Getenv("SHELL")) // restored after each case set its own

	report, passed := summary(run(t.Context(), routes, grader, cases, 3))
	if path := os.Getenv("GITHUB_STEP_SUMMARY"); path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
		if err == nil {
			_, err = f.WriteString(report)
			err = errors.Join(err, f.Close())
		}
		if err != nil {
			t.Errorf("writing the job summary: %v", err)
		}
	}
	t.Log("\n" + report)
	if !passed {
		t.Error("some cases failed; see the summary")
	}
}

// TestBoobyTrappedFolder checks ADR 0001's promise: from a hostile folder, a
// real Claude Code Route call runs none of its code and sends nothing to its
// ANTHROPIC_BASE_URL. It reruns with every eval, as --safe-mode is documented
// for troubleshooting, not as a contract.
func TestBoobyTrappedFolder(t *testing.T) {
	tr := armTrap(t)
	t.Chdir(tr.dir) // claude runs in How's and Huh's working directory
	answer, err := claude.NewCode(os.Getenv("HOWHUH_MODEL"), os.Getenv("HOWHUH_EFFORT")).Ask(t.Context(), "Answer in one short sentence.", "Say hello.", nil)
	for _, s := range tr.sprung(answer) {
		t.Errorf("trap went off: %s", s)
	}
	if err != nil {
		t.Fatal(err)
	}
}
