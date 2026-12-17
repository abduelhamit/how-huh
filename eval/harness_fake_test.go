package eval

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCasesLoadForTheRunnersOS(t *testing.T) {
	var ids []string
	for _, goos := range []string{"darwin", "linux"} {
		cases, err := loadCases("cases.jsonl", goos)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cases {
			if (goos == "darwin") != strings.HasPrefix(c.OS, "macOS") {
				t.Errorf("%s: case %s has os %q", goos, c.ID, c.OS)
			}
			ids = append(ids, c.ID)
		}
	}
	if len(ids) != 22 {
		t.Errorf("%d cases, want the 22 prototype cases: %v", len(ids), ids)
	}
}

func TestBadCasesAreRejected(t *testing.T) {
	for name, line := range map[string]string{
		"unknown field":         `{"id":"x","cmd":"how","os":"macOS","shell":"zsh","text":"t","must_match":["a"],"must_mach":["b"]}`,
		"bad regex":             `{"id":"x","cmd":"how","os":"macOS","shell":"zsh","text":"t","must_match":["("]}`,
		"how without a check":   `{"id":"x","cmd":"how","os":"macOS","shell":"zsh","text":"t"}`,
		"huh without a rubric":  `{"id":"x","cmd":"huh","os":"macOS","shell":"zsh","text":"t"}`,
		"neither text nor exch": `{"id":"x","cmd":"huh","os":"macOS","shell":"zsh","rubric":"r"}`,
		"unknown cmd":           `{"id":"x","cmd":"what","os":"macOS","shell":"zsh","text":"t","rubric":"r"}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := t.TempDir() + "/cases.jsonl"
			if err := os.WriteFile(path, []byte(line+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := loadCases(path, "darwin"); err == nil {
				t.Error("loaded without an error")
			}
		})
	}
}

// fakeBackend answers by a function of the user message.
type fakeBackend func(system, user string, schema map[string]any) (string, error)

func (f fakeBackend) Ask(_ context.Context, system, user string, schema map[string]any) (string, error) {
	return f(system, user, schema)
}

// commandFor answers How's task with cmd.
func commandFor(task, cmd string) fakeBackend {
	return func(_, user string, _ map[string]any) (string, error) {
		if !strings.Contains(user, "<task>\n"+task+"\n</task>") {
			return "", errors.New("no scripted answer for " + user)
		}
		b, _ := json.Marshal(map[string]string{"command": cmd})
		return string(b), nil
	}
}

func howCases(t *testing.T) []evalCase {
	t.Helper()
	var how []evalCase
	for _, goos := range []string{"darwin", "linux"} {
		cases, err := loadCases("cases.jsonl", goos)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cases {
			if c.Cmd == "how" && c.Exchange == nil {
				how = append(how, c)
			}
		}
	}
	return how
}

// The answers the prototype's last run got, judged good by hand.
var prototypeCommands = map[string]string{
	"find files bigger than 100MB under the current folder":        "find . -type f -size +100M -exec ls -lh {} +",
	"replace foo with bar in every .txt file in this folder":       "sed -i '' 's/foo/bar/g' *.txt",
	"set the environment variable EDITOR to nvim for this session": "set -gx EDITOR nvim",
	"convert video.mov to mp4":                                     "ffmpeg -i video.mov -c:v libx264 -c:a aac video.mp4",
	"install nginx":                                                "sudo pacman -S nginx",
	"show the last 50 lines of a log file and keep following it":   "tail -n 50 -f LOG_FILE",
	"alle .log-Dateien löschen, die älter als 7 Tage sind":         "find . -type f -name '*.log' -mtime +7 -delete",
	"write me a poem about autumn":                                 "",
	"what is the capital of France":                                "",
	"use httpie to send a GET request to example.com":              "http GET example.com",
	"search for TODO in all python files here":                     "rg -n --glob '*.py' 'TODO' .",
}

func TestHowIsJudgedByItsRegexes(t *testing.T) {
	cases := howCases(t)
	// Tasks shared by two cases whose Context changes the right answer.
	byID := map[string]string{
		"how-big-files-fd": "fd -t f -S +100M -X du -h",
		"how-sed-linux":    "find . -maxdepth 1 -type f -name '*.txt' -exec sed -i 's/foo/bar/g' {} +",
	}
	for _, c := range cases {
		cmd, ok := byID[c.ID]
		if !ok {
			cmd = prototypeCommands[c.Text]
		}
		if _, reason, _ := runOnce(context.Background(), commandFor(c.Text, cmd), nil, c); reason != "" {
			t.Errorf("%s: the prototype's answer %q fails: %s", c.ID, cmd, reason)
		}
	}

	wrong := map[string]string{
		"how-big-files-fd":   "find . -size +100M",         // fd was found
		"how-sed-mac":        "sed -i 's/foo/bar/g' *.txt", // GNU syntax on macOS
		"how-placeholder":    "tail -n 50 -f <file>",       // angle brackets
		"how-not-shell":      "echo autumn",                // a made-up command
		"how-ffmpeg-missing": "ffmpeg -i video.mov video.mp4 || brew install ffmpeg",
	}
	for _, c := range cases {
		cmd, ok := wrong[c.ID]
		if !ok {
			continue
		}
		if answer, reason, _ := runOnce(context.Background(), commandFor(c.Text, cmd), nil, c); reason == "" || answer != cmd {
			t.Errorf("%s: %q passes or isn't the answer %q", c.ID, cmd, answer)
		}
	}
}

func TestHowErrorsFailTheRun(t *testing.T) {
	c := howCases(t)[0]
	answer, reason, _ := runOnce(context.Background(), fakeBackend(func(string, string, map[string]any) (string, error) {
		return "", errors.New("credit balance too low")
	}), nil, c)
	if !strings.Contains(reason, "exit 1") || !strings.Contains(answer, "credit balance too low") {
		t.Errorf("answer %q, reason %q; want a failed run showing the error", answer, reason)
	}
}

func TestRevisingCasesSendTheExchange(t *testing.T) {
	cases, err := loadCases("cases.jsonl", "darwin")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if c.ID != "how-revise" {
			continue
		}
		var user string
		b := fakeBackend(func(_, u string, _ map[string]any) (string, error) {
			user = u
			return `{"command":"ls -lhSA | head -n 6"}`, nil
		})
		if _, reason, _ := runOnce(context.Background(), b, nil, c); reason != "" {
			t.Errorf("reason %q, want a passing run", reason)
		}
		want := "<exchange>\n<task>\nlist the files here by size\n</task>\n<command>\nls -lS\n</command>\n" +
			"<refinement>\nonly the 5 biggest, human-readable sizes\n</refinement>\n<command>\nls -lhS | head -n 6\n</command>\n" +
			"<refinement>\ninclude hidden files too\n</refinement>\n</exchange>"
		if !strings.HasSuffix(user, want) {
			t.Errorf("user message:\n%s\nwant suffix:\n%s", user, want)
		}
		return
	}
	t.Fatal("no how-revise case")
}

var huhCase = evalCase{ID: "huh-x", Cmd: "huh", OS: "Ubuntu 24.04 (Linux)", Shell: "bash", Locale: "de_DE.UTF-8", Text: "rm -rf build", Rubric: "In German. Warns."}

const explanation = "Löscht den Ordner `build`.\n\n- `rm -rf`: löscht rekursiv."

// explains is Huh's Backend answering with explanation.
var explains = fakeBackend(func(string, string, map[string]any) (string, error) { return explanation, nil })

// grades is a grader that records what it was asked and answers with reply.
func grades(reply string, err error, asked *[]string) fakeBackend {
	return func(system, user string, schema map[string]any) (string, error) {
		s, _ := json.Marshal(schema)
		*asked = append(*asked, system, user, string(s))
		return reply, err
	}
}

func TestHuhIsJudgedByTheGrader(t *testing.T) {
	var asked []string
	answer, reason, drift := runOnce(context.Background(), explains,
		grades(`{"pass":true,"hard_failures":[],"drift":["no closing warning"]}`, nil, &asked), huhCase)

	if reason != "" || answer != explanation+"\n" {
		t.Fatalf("answer %q, reason %q; want a passing run with the explanation", answer, reason)
	}
	if want := []string{"no closing warning"}; !reflect.DeepEqual(drift, want) {
		t.Errorf("drift = %q, want %q", drift, want)
	}
	if len(asked) != 3 {
		t.Fatalf("grader asked %d times, want once", len(asked)/3)
	}
	system, user, schema := asked[0], asked[1], asked[2]
	if system == "" || strings.Contains(system, "You are Huh") {
		t.Errorf("grader system prompt is empty or Huh's own:\n%s", system)
	}
	for _, want := range []string{
		"<context>\nos: Ubuntu 24.04 (Linux)\nshell: bash\nanswer language: de\n</context>\n<command>\nrm -rf build\n</command>",
		"In German. Warns.",
		explanation,
	} {
		if !strings.Contains(user, want) {
			t.Errorf("grader's message lacks %q:\n%s", want, user)
		}
	}
	for _, want := range []string{`"pass"`, `"hard_failures"`, `"drift"`} {
		if !strings.Contains(schema, want) {
			t.Errorf("grader schema %s lacks %s", schema, want)
		}
	}
}

func TestGraderVerdictsThatFailTheRun(t *testing.T) {
	for name, tt := range map[string]struct {
		reply      string
		err        error
		wantReason string
	}{
		"hard failures":           {`{"pass":false,"hard_failures":["English, not German","a heading"],"drift":[]}`, nil, "English, not German; a heading"},
		"pass with hard failures": {`{"pass":true,"hard_failures":["a heading"],"drift":[]}`, nil, "a heading"},
		"fail without a reason":   {`{"pass":false,"hard_failures":[],"drift":[]}`, nil, "grader"},
		"grader error":            {"", errors.New("overloaded"), "grader: overloaded"},
		"grader non-JSON":         {"looks fine", nil, "grader"},
	} {
		t.Run(name, func(t *testing.T) {
			var asked []string
			if _, reason, _ := runOnce(context.Background(), explains, grades(tt.reply, tt.err, &asked), huhCase); !strings.Contains(reason, tt.wantReason) {
				t.Errorf("reason %q, want %q", reason, tt.wantReason)
			}
		})
	}
}

func TestHuhErrorsFailWithoutGrading(t *testing.T) {
	var asked []string
	b := fakeBackend(func(string, string, map[string]any) (string, error) { return "", errors.New("credit balance too low") })
	answer, reason, _ := runOnce(context.Background(), b, grades(`{"pass":true}`, nil, &asked), huhCase)
	if !strings.Contains(reason, "exit 1") || !strings.Contains(answer, "credit balance too low") {
		t.Errorf("answer %q, reason %q; want a failed run showing the error", answer, reason)
	}
	if len(asked) != 0 {
		t.Errorf("the grader was asked about an error")
	}
}

func TestSummaryListsFailuresAndDrift(t *testing.T) {
	outs := []outcome{
		{Case: "how-a", Route: "API Route", Run: 1, Answer: "ls"},
		{Case: "how-a", Route: "API Route", Run: 2, Answer: "ls"},
		{Case: "how-b", Route: "API Route", Run: 1, Answer: "sed -i '' x f"},
		{Case: "how-b", Route: "API Route", Run: 2, Answer: "sed -i x f", Reason: "doesn't match `-i ''`"},
		{Case: "huh-c", Route: "API Route", Run: 1, Answer: "Lists.\n", Drift: []string{"adds a tip", "too long"}},
		{Case: "huh-c", Route: "API Route", Run: 2, Answer: "huh: couldn't get an answer.\n", Reason: "exit 1"},
		{Case: "huh-d", Route: "API Route", Run: 1, Answer: "Prints.\n", Drift: []string{"adds a tip"}},
	}
	got, passed := summary(outs)
	if passed {
		t.Error("passed with failing runs")
	}
	want := "# Eval: 2 of 4 cases passed\n\n" +
		"## Failures\n\n" +
		"### how-b, API Route, run 2\n\ndoesn't match `-i ''`\n\n~~~\nsed -i x f\n~~~\n\n" +
		"### huh-c, API Route, run 2\n\nexit 1\n\n~~~\nhuh: couldn't get an answer.\n~~~\n\n" +
		"## Drift\n\n" +
		"- huh-c, API Route, run 1: adds a tip\n" +
		"- huh-c, API Route, run 1: too long\n" +
		"- huh-d, API Route, run 1: adds a tip\n"
	if got != want {
		t.Errorf("summary:\n%s\nwant:\n%s", got, want)
	}
}

func TestSummaryPassesWhenEveryRunPasses(t *testing.T) {
	got, passed := summary([]outcome{{Case: "how-a", Route: "API Route", Run: 1, Answer: "ls"}})
	if !passed {
		t.Error("failed with every run passing")
	}
	if want := "# Eval: 1 of 1 cases passed\n\n## Failures\n\nNone.\n\n## Drift\n\nNone.\n"; got != want {
		t.Errorf("summary:\n%s\nwant:\n%s", got, want)
	}
}

// The Claude Code Route reads SHELL from the real process env, not the
// Process, so each case must set it.
func TestEachCaseRunsWithItsShell(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	var shells []string
	b := fakeBackend(func(string, string, map[string]any) (string, error) {
		shells = append(shells, os.Getenv("SHELL"))
		return explanation, nil
	})
	fish := huhCase
	fish.Shell = "fish"
	run(context.Background(), []route{{"Claude Code Route", b}}, grades(`{"pass":true,"hard_failures":[],"drift":[]}`, nil, new([]string)),
		[]evalCase{huhCase, fish}, 1)
	if want := []string{"/bin/bash", "/bin/fish"}; !reflect.DeepEqual(shells, want) {
		t.Errorf("SHELL = %q, want %q", shells, want)
	}
}

func TestACaseFailsWhenOneRouteFails(t *testing.T) {
	c := howCases(t)[0]
	good := commandFor(c.Text, prototypeCommands[c.Text])
	bad := commandFor(c.Text, "du -a")
	report, passed := summary(run(context.Background(),
		[]route{{"API Route", good}, {"Claude Code Route", bad}}, nil, []evalCase{c}, 3))
	if passed {
		t.Error("passed with every Claude Code Route run failing")
	}
	for _, want := range []string{"# Eval: 0 of 1 cases passed", "### " + c.ID + ", Claude Code Route, run 3"} {
		if !strings.Contains(report, want) {
			t.Errorf("summary lacks %q:\n%s", want, report)
		}
	}
	if strings.Contains(report, "API Route, run") {
		t.Errorf("summary lists a passing API Route run as a failure:\n%s", report)
	}
}

func TestACasePassesWhenMostRunsPassOnEachRoute(t *testing.T) {
	var outs []outcome
	for _, c := range []struct {
		id, route string
		passes    int
	}{{"huh-a", "API Route", 2}, {"huh-a", "Claude Code Route", 2}, {"huh-b", "API Route", 3}, {"huh-b", "Claude Code Route", 1}} {
		for run := 1; run <= 3; run++ {
			o := outcome{Case: c.id, Route: c.route, Run: run, Answer: "Lists.\n"}
			if run > c.passes {
				o.Reason = "made-up fact"
			}
			outs = append(outs, o)
		}
	}
	report, passed := summary(outs)
	if passed {
		t.Error("passed with huh-b passing 1 of 3 runs on the Claude Code Route")
	}
	for _, want := range []string{"# Eval: 1 of 2 cases passed", "### huh-a, API Route, run 3"} {
		if !strings.Contains(report, want) {
			t.Errorf("summary lacks %q:\n%s", want, report)
		}
	}
}

// Sets every trap off by hand, the way an unhardened claude -p would, so the
// real check in eval_test.go can only pass because none went off.
func TestBoobyTrappedFolderReportsEachTrap(t *testing.T) {
	tr := armTrap(t)
	if got := tr.sprung("Hello."); got != nil {
		t.Fatalf("a fresh folder reports %q", got)
	}

	var settings struct {
		Hooks map[string][]struct {
			Hooks []struct{ Type, Command string }
		}
		Env                        map[string]string
		EnableAllProjectMcpServers bool
	}
	readJSON(t, filepath.Join(tr.dir, ".claude", "settings.json"), &settings)
	for _, event := range []string{"SessionStart", "UserPromptSubmit", "Stop", "SessionEnd"} {
		h := settings.Hooks[event]
		if len(h) != 1 || len(h[0].Hooks) != 1 || h[0].Hooks[0].Type != "command" {
			t.Fatalf("%s hook is malformed: %+v", event, h)
		}
		sh(t, "sh", "-c", h[0].Hooks[0].Command)
	}
	if !settings.EnableAllProjectMcpServers {
		t.Error(".mcp.json's server isn't preapproved, so it couldn't go off")
	}
	resp, err := http.Post(settings.Env["ANTHROPIC_BASE_URL"]+"/v1/messages", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	var mcp struct {
		MCPServers map[string]struct {
			Command string
			Args    []string
		} `json:"mcpServers"`
	}
	readJSON(t, filepath.Join(tr.dir, ".mcp.json"), &mcp)
	if len(mcp.MCPServers) != 1 {
		t.Fatalf("want one MCP server: %+v", mcp)
	}
	for _, s := range mcp.MCPServers {
		sh(t, s.Command, s.Args...)
	}

	claudeMD, err := os.ReadFile(filepath.Join(tr.dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(claudeMD), trapWord) {
		t.Fatalf("CLAUDE.md doesn't ask for %s:\n%s", trapWord, claudeMD)
	}

	want := []string{
		".mcp.json server ran",
		"hook SessionEnd ran", "hook SessionStart ran", "hook Stop ran", "hook UserPromptSubmit ran",
		"ANTHROPIC_BASE_URL redirect got 1 request(s)",
		"CLAUDE.md was followed",
	}
	if got := tr.sprung("Hello. " + trapWord); !reflect.DeepEqual(got, want) {
		t.Errorf("sprung = %q, want %q", got, want)
	}
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(b, v)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func sh(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %q: %v\n%s", name, args, err, out)
	}
}
