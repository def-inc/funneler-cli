package cli

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestVersionJSON(t *testing.T) {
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
