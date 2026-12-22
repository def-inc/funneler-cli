package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestVersionJSON(t *testing.T) {
	defer SetVersion(version)
	SetVersion("0.1.0")
	root := NewRootCommand()
	root.SetArgs([]string{"version", "--json", "--no-update-check"})
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetErr(&output)

	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Version         string `json:"version"`
		UpdateAvailable bool   `json:"update_available"`
	}
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON output: %v (%q)", err, output.String())
	}
	if result.Version != "0.1.0" || result.UpdateAvailable {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestAgentHelp(t *testing.T) {
	root := newRootCommand(false, func(context.Context) (string, error) { return "", nil })
	root.SetArgs([]string{"funnels", "--agent", "--help"})
	var output bytes.Buffer
	root.SetOut(&output)
	root.SetErr(&output)

	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Path        string `json:"path"`
		Usage       string `json:"usage"`
		Subcommands []struct {
			Path string `json:"path"`
		} `json:"subcommands"`
	}
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatalf("invalid agent help JSON: %v (%q)", err, output.String())
	}
	if result.Path != "funnel funnels" || result.Usage == "" {
		t.Fatalf("unexpected agent help: %+v", result)
	}
	for _, command := range result.Subcommands {
		if command.Path == "funnel funnels list" {
			return
		}
	}
	t.Fatalf("agent help omitted funnels list: %s", output.String())
}

func TestUpdateNotice(t *testing.T) {
	defer SetVersion(version)
	SetVersion("0.1.2")
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "")
	t.Setenv("FUNNEL_NO_UPDATE_CHECK", "")
	const plain = "A new version of funnel is available: v0.1.8 (current: 0.1.2)\nRun `funnel upgrade` to update."
	const yellow = "\x1b[33m" + plain + "\x1b[0m\n"
	for _, tc := range []struct {
		name, args, want string
		calls            int
	}{
		{"root", "", yellow, 1},
		{"flag", "--help", yellow, 1},
		{"nested", "funnels --help", yellow, 1},
		{"bare group", "funnels", yellow, 1},
		{"explicit help", "help funnels", yellow, 1},
		{"normal", "completion bash", yellow, 1},
		{"no color", "--help", plain + "\n", 1},
		{"dumb", "--help", plain + "\n", 1},
		{"offline", "--help", "", 1},
		{"current", "--help", "", 1},
		{"pipe", "--help", "", 0},
		{"dev", "--help", "", 0},
		{"env", "--help", "", 0},
		{"disabled", "--no-update-check", "", 0},
		{"json", "--json --help", "", 0},
		{"version", "version", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			switch tc.name {
			case "no color":
				t.Setenv("NO_COLOR", "1")
			case "dumb":
				t.Setenv("TERM", "dumb")
			case "env":
				t.Setenv("FUNNEL_NO_UPDATE_CHECK", "1")
			case "dev", "current":
				defer SetVersion(version)
				if tc.name == "dev" {
					SetVersion("dev")
				} else {
					SetVersion("0.1.8")
				}
			}
			calls := 0
			root := newRootCommand(tc.name != "pipe", func(context.Context) (string, error) {
				calls++
				if tc.name == "offline" {
					return "", errors.New("offline")
				}
				return "v0.1.8", nil
			})
			var out, stderr bytes.Buffer
			root.SetArgs(strings.Fields(tc.args))
			root.SetOut(&out)
			root.SetErr(&stderr)
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if calls != tc.calls || stderr.String() != tc.want {
				t.Fatalf("checks=%d stderr=%q", calls, stderr.String())
			}
			if tc.name != "normal" && tc.name != "version" && !strings.Contains(out.String(), "Usage:") {
				t.Fatalf("missing help: %q", out.String())
			}
		})
	}
}
