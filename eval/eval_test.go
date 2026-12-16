//go:build eval

package eval

import (
	"errors"
	"os"
	"runtime"
	"testing"

	"github.com/abduelhamit/how-huh/internal/claude"
)

// graderModel is pinned, so a new Sonnet can't move the bar unnoticed.
const graderModel = "claude-sonnet-5-5"

// TestEval runs this runner's cases 3 times on each real Route, bypassing
// Route selection, and writes the summary to the GitHub job summary.
func TestEval(t *testing.T) {
	cases, err := loadCases("cases.jsonl", runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	// Built before the grader: both read HOWHUH_MODEL when built.
	routes := []route{{"API Route", claude.NewAPI()}}
	t.Setenv("HOWHUH_MODEL", graderModel)
	grader := claude.NewAPI()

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
