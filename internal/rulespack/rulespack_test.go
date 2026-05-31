package rulespack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReplaceManagedBlockPreservesUserContent(t *testing.T) {
	existing := strings.Join([]string{
		"# Project Notes",
		"",
		"Keep this line.",
		"",
		StartMarker,
		"old generated content",
		EndMarker,
		"",
		"Keep this footer.",
		"",
	}, "\n")
	block := StartMarker + "\nnew generated content\n" + EndMarker + "\n"

	got := ReplaceManagedBlock(existing, block)
	if !strings.Contains(got, "Keep this line.") {
		t.Fatalf("expected header content to be preserved:\n%s", got)
	}
	if !strings.Contains(got, "Keep this footer.") {
		t.Fatalf("expected footer content to be preserved:\n%s", got)
	}
	if strings.Contains(got, "old generated content") {
		t.Fatalf("expected old generated content to be replaced:\n%s", got)
	}
	if !strings.Contains(got, "new generated content") {
		t.Fatalf("expected new generated content:\n%s", got)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ConfigFile)

	want := Config{Snippets: []string{"python", "git", "python"}}
	if err := WriteConfig(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadConfig(path)
	if err != nil {
		t.Fatal(err)
	}

	joined := strings.Join(got.Snippets, ",")
	if joined != "git,python" {
		t.Fatalf("unexpected snippets %q", joined)
	}
}

func TestInitCreatesConfigAndAgents(t *testing.T) {
	dir := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(wd); err != nil {
			t.Fatal(err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}

	if _, err := Init([]string{"git", "docker"}); err != nil {
		t.Fatal(err)
	}

	agentsData, err := os.ReadFile(AgentsFile)
	if err != nil {
		t.Fatal(err)
	}
	agents := string(agentsData)
	for _, want := range []string{StartMarker, "## Git", "## Docker", EndMarker} {
		if !strings.Contains(agents, want) {
			t.Fatalf("expected %q in generated AGENTS.md:\n%s", want, agents)
		}
	}

	configData, err := os.ReadFile(ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	config := string(configData)
	for _, want := range []string{"# Agent Rules Pack project configuration", "- docker", "- git"} {
		if !strings.Contains(config, want) {
			t.Fatalf("expected %q in .agents.yml:\n%s", want, config)
		}
	}
}

func TestParseSnippetDocumentWithFrontMatter(t *testing.T) {
	doc := strings.Join([]string{
		"---",
		"name: testing",
		"description: Test workflow guidance.",
		"version: 0.1.0",
		"tags:",
		"  - testing",
		"dependencies:",
		"  - git",
		"---",
		"## Testing",
		"",
		"- Run focused tests first.",
	}, "\n")

	got := parseSnippetDocument("fallback", "/tmp/testing.md", doc)
	if got.Name != "testing" {
		t.Fatalf("unexpected name %q", got.Name)
	}
	if got.Description != "Test workflow guidance." {
		t.Fatalf("unexpected description %q", got.Description)
	}
	if strings.Join(got.Tags, ",") != "testing" {
		t.Fatalf("unexpected tags %#v", got.Tags)
	}
	if strings.Join(got.Dependencies, ",") != "git" {
		t.Fatalf("unexpected dependencies %#v", got.Dependencies)
	}
	if !strings.Contains(got.Body, "## Testing") {
		t.Fatalf("expected body without front matter:\n%s", got.Body)
	}
}

func TestSnippetDirUsesXDGDataHome(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)

	want := filepath.Join(dir, "agent-rules-pack", "snippets")
	if got := SnippetDir(); got != want {
		t.Fatalf("SnippetDir() = %q, want %q", got, want)
	}
}

func TestSnippetDirDefaultsToUserLocalShare(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", home)

	want := filepath.Join(home, ".local", "share", "agent-rules-pack", "snippets")
	if got := SnippetDir(); got != want {
		t.Fatalf("SnippetDir() = %q, want %q", got, want)
	}
}

func TestReadsLocalSnippetFromXDGDataHome(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)

	dir := filepath.Join(dataHome, "agent-rules-pack", "snippets")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "testing.md"), []byte("## Testing\n\n- Use XDG.\n"), 0644); err != nil {
		t.Fatal(err)
	}

	snippet, err := GetSnippet("testing")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(snippet.Body, "Use XDG") {
		t.Fatalf("unexpected snippet body:\n%s", snippet.Body)
	}
}
