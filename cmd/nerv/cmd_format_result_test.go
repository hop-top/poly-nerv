//go:build !windows

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// jsonDoc fails unless stdout is exactly one JSON document, and
// returns it decoded.
func jsonDoc(t *testing.T, name, stdout string) any {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(stdout))
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("%s: stdout is not a JSON document: %v\nstdout:\n%q", name, err, stdout)
	}
	if dec.More() {
		t.Fatalf("%s: stdout holds more than one document:\n%s", name, stdout)
	}
	return v
}

func yamlDoc(t *testing.T, name, stdout string) any {
	t.Helper()
	var v any
	if err := yaml.NewDecoder(bytes.NewReader([]byte(stdout))).Decode(&v); err != nil {
		t.Fatalf("%s: stdout is not a YAML document: %v\nstdout:\n%q", name, err, stdout)
	}
	return v
}

// TestToggleLeaves_ResultDocument: real (non dry-run) enable/disable
// runs print one result document under json/yaml, prose under table.
func TestToggleLeaves_ResultDocument(t *testing.T) {
	bin := buildNerv(t)
	cases := []struct {
		name string
		args []string
		want string // substring of the json document
	}{
		{"disable-hooks", []string{"disable", "hooks", "live-hook"}, `"changed":["live-hook"]`},
		{"disable-events", []string{"disable", "events", "PreToolUse"}, `"changed":["PreToolUse"]`},
		{"disable-bindings", []string{"disable", "bindings", "live-hook:PreCompact"}, `"changed":["live-hook:PreCompact"]`},
		{"enable-hooks", []string{"enable", "hooks", "dark-hook"}, `"changed":["dark-hook"]`},
		{"enable-events", []string{"enable", "events", "SessionStart"}, `"changed":["SessionStart"]`},
		{"enable-bindings", []string{"enable", "bindings", "live-hook:PostToolUse"}, `"changed":["live-hook:PostToolUse"]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			run := func(format string) string {
				project := t.TempDir()
				seedToggleProject(t, project)
				args := append(append([]string{}, tc.args...), "--confirm=yes", "--no-confirm", "--format", format)
				stdout, stderr, code := runInProject(t, bin, project, args...)
				if code != 0 {
					t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
				}
				return stdout
			}
			out := run("json")
			jsonDoc(t, tc.name, out)
			if !strings.Contains(strings.ReplaceAll(out, " ", ""), strings.ReplaceAll(tc.want, " ", "")) &&
				!strings.Contains(strings.ReplaceAll(strings.ReplaceAll(out, "\n", ""), " ", ""), tc.want) {
				t.Errorf("json lacks %s:\n%s", tc.want, out)
			}
			yamlDoc(t, tc.name, run("yaml"))
			if tbl := run("table"); strings.HasPrefix(strings.TrimSpace(tbl), "{") {
				t.Errorf("table output looks like JSON:\n%s", tbl)
			}
		})
	}
}

// TestToggleLeaves_NoChangeStillDocument: the "nothing changed" path
// must also be a document, not prose.
func TestToggleLeaves_NoChangeStillDocument(t *testing.T) {
	bin := buildNerv(t)
	project := t.TempDir()
	seedToggleProject(t, project)
	stdout, stderr, code := runInProject(t, bin, project,
		"enable", "hooks", "live-hook", "--confirm=yes", "--no-confirm", "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, stdout, stderr)
	}
	jsonDoc(t, "enable no-op", stdout)
}

// TestEmptyResults_AreValidDocuments: zero-row reads print [] (or an
// empty document), never nothing.
func TestEmptyResults_AreValidDocuments(t *testing.T) {
	bin := buildNerv(t)
	project := t.TempDir()

	stdout, stderr, code := runInProject(t, bin, project,
		"lint", "--format", "json")
	if code != 0 {
		t.Fatalf("lint exit %d\n%s\n%s", code, stdout, stderr)
	}
	if v, ok := jsonDoc(t, "lint", stdout).([]any); !ok || len(v) != 0 {
		t.Errorf("lint empty = %#v, want []", v)
	}
	yamlDoc(t, "lint yaml", func() string {
		o, _, _ := runInProject(t, bin, project, "lint", "--format", "yaml")
		return o
	}())

	// replay with an empty event log: --last 5 over zero events.
	stdout, stderr, code = runInProject(t, bin, project,
		"replay", "--last", "5", "--format", "json")
	if code != 0 {
		t.Fatalf("replay exit %d\n%s\n%s", code, stdout, stderr)
	}
	if v, ok := jsonDoc(t, "replay", stdout).([]any); !ok || len(v) != 0 {
		t.Errorf("replay empty = %#v, want []", v)
	}
}

// TestInstallAdd_ResultDocument: install add with no detected CLIs
// reports {installed: [], skipped: N} as a document.
func TestInstallAdd_ResultDocument(t *testing.T) {
	bin := buildNerv(t)
	project := t.TempDir()
	home := filepath.Join(project, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runInProjectEnv(t, bin, project,
		[]string{"HOME=" + home, "PATH=/usr/bin:/bin"},
		"install", "add", "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, stdout, stderr)
	}
	m, ok := jsonDoc(t, "install add", stdout).(map[string]any)
	if !ok {
		t.Fatalf("not an object: %s", stdout)
	}
	if _, ok := m["installed"].([]any); !ok {
		t.Errorf("installed missing or null: %s", stdout)
	}
	if _, ok := m["skipped"]; !ok {
		t.Errorf("skipped missing: %s", stdout)
	}
}

// TestUpgrade_FormatHonoured: upgrade prints a document under json.
func TestUpgrade_FormatHonoured(t *testing.T) {
	bin := buildNerv(t)
	project := t.TempDir()
	stdout, _, code := runInProject(t, bin, project, "upgrade", "--format", "json")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	m, ok := jsonDoc(t, "upgrade", stdout).(map[string]any)
	if !ok || m["install_command"] == nil {
		t.Errorf("upgrade doc = %s", stdout)
	}
	yamlDoc(t, "upgrade yaml", func() string {
		o, _, _ := runInProject(t, bin, project, "upgrade", "--format", "yaml")
		return o
	}())
}

// TestInboxShow_FormatHonoured: yaml is YAML, json is JSON.
func TestInboxShow_FormatHonoured(t *testing.T) {
	bin := buildNerv(t)
	project := t.TempDir()
	seedInbox(t, filepath.Join(project, "xdg-state"))
	stdout, stderr, code := runInProject(t, bin, project,
		"inbox", "show", "m-new", "--format", "yaml")
	if code != 0 {
		t.Fatalf("exit %d\n%s\n%s", code, stdout, stderr)
	}
	if strings.HasPrefix(strings.TrimSpace(stdout), "{") {
		t.Errorf("yaml output is JSON:\n%s", stdout)
	}
	m, ok := yamlDoc(t, "inbox show yaml", stdout).(map[string]any)
	if !ok || m["msg_id"] != "m-new" {
		t.Errorf("yaml doc = %v", m)
	}
	stdout, _, _ = runInProject(t, bin, project,
		"inbox", "show", "m-new", "--format", "json")
	jsonDoc(t, "inbox show json", stdout)
}

// TestDaemonLifecycle_ResultDocument drives start, reload and stop
// against a stub nervd inside a throwaway runtime dir.
func TestDaemonLifecycle_ResultDocument(t *testing.T) {
	bin := buildNerv(t)
	project := t.TempDir()
	stubDir := filepath.Join(project, "stub")
	if err := os.MkdirAll(stubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stubDir, "nervd"),
		[]byte("#!/bin/sh\ntrap '' HUP; exec sleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := []string{
		"PATH=" + stubDir + ":/usr/bin:/bin",
		"XDG_RUNTIME_DIR=" + project,
	}
	for _, step := range []struct{ verb, action string }{
		{"start", "start"}, {"reload", "reload"}, {"stop", "stop"},
	} {
		stdout, stderr, code := runInProjectEnv(t, bin, project, env,
			"daemon", step.verb, "--confirm=yes", "--format", "json")
		if code != 0 {
			t.Fatalf("daemon %s exit %d\n%s\n%s", step.verb, code, stdout, stderr)
		}
		m, ok := jsonDoc(t, "daemon "+step.verb, stdout).(map[string]any)
		if !ok || m["action"] != step.action {
			t.Errorf("daemon %s doc = %s", step.verb, stdout)
		}
	}
}
