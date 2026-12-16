package eval

import (
	"context"
	"encoding/json"
	"errors"
	"os"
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

// commandFor answers How with the command the task maps to.
func commandFor(commands map[string]string) fakeBackend {
	return func(_, user string, _ map[string]any) (string, error) {
		for task, cmd := range commands {
			if strings.Contains(user, "<task>\n"+task+"\n</task>") {
				b, _ := json.Marshal(map[string]string{"command": cmd})
				return string(b), nil
			}
		}
		return "", errors.New("no scripted answer for " + user)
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
		got := run(context.Background(), []route{{"API Route", commandFor(map[string]string{c.Text: cmd})}}, nil, []evalCase{c}, 1)
		if len(got) != 1 || got[0].Reason != "" {
			t.Errorf("%s: the prototype's answer %q fails: %+v", c.ID, cmd, got)
		}
	}

	wrong := map[string]string{
		"how-big-files-fd":   "find . -size +100M",         // fd was found
		"how-sed-mac":        "sed -i 's/foo/bar/g' *.txt", // GNU syntax on macOS
		"how-placeholder":    "tail -n 50 -f <file>",       // angle brackets
		"how-not-shell":      "echo autumn",                // a made-up command
		"how-ffmpeg-missing": "brew install ffmpeg && ffmpeg -i video.mov video.mp4",
	}
	for _, c := range cases {
		cmd, ok := wrong[c.ID]
		if !ok {
			continue
		}
		got := run(context.Background(), []route{{"API Route", commandFor(map[string]string{c.Text: cmd})}}, nil, []evalCase{c}, 1)
		if len(got) != 1 || got[0].Reason == "" || got[0].Answer != cmd {
			t.Errorf("%s: %q passes or isn't the answer: %+v", c.ID, cmd, got)
		}
	}
}

func TestHowErrorsFailTheRun(t *testing.T) {
	c := howCases(t)[0]
	got := run(context.Background(), []route{{"API Route", fakeBackend(func(string, string, map[string]any) (string, error) {
		return "", errors.New("credit balance too low")
	})}}, nil, []evalCase{c}, 1)
	if len(got) != 1 || !strings.Contains(got[0].Reason, "exit 1") || !strings.Contains(got[0].Answer, "credit balance too low") {
		t.Errorf("got %+v, want a failed run showing the error", got)
	}
}
