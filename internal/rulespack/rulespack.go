package rulespack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/viper"
	"go.yaml.in/yaml/v3"
)

const (
	ConfigFile  = ".agents.yml"
	AgentsFile  = "AGENTS.md"
	StartMarker = "<!-- agent-rules-pack:start -->"
	EndMarker   = "<!-- agent-rules-pack:end -->"
)

type Snippet struct {
	Name         string
	Description  string
	Version      string
	Tags         []string
	Dependencies []string
	Body         string
}

type Config struct {
	Snippets []string `mapstructure:"snippets" yaml:"snippets"`
}

var builtinSnippets = map[string]Snippet{
	"git": {
		Name:        "git",
		Description: "Git workflow and commit hygiene for coding agents.",
		Version:     "0.1.0",
		Tags:        []string{"vcs", "workflow"},
		Body: "## Git\n\n" +
			"- Inspect the working tree before editing with `git status --short`.\n" +
			"- Do not overwrite user changes or run destructive Git commands unless explicitly requested.\n" +
			"- Keep commits focused and include tests or verification notes when changing behavior.\n" +
			"- Prefer small, reviewable diffs and clear commit messages.\n",
	},
	"docker": {
		Name:        "docker",
		Description: "Docker build and compose guidance for coding agents.",
		Version:     "0.1.0",
		Tags:        []string{"containers", "devops"},
		Body: "## Docker\n\n" +
			"- Keep Dockerfiles reproducible and cache-friendly.\n" +
			"- Use `.dockerignore` to avoid copying build outputs, credentials, and dependency caches.\n" +
			"- Prefer non-root runtime users for application images when practical.\n" +
			"- Document required ports, volumes, and environment variables near compose files.\n",
	},
	"golang": {
		Name:        "golang",
		Description: "Go project conventions for coding agents.",
		Version:     "0.1.0",
		Tags:        []string{"go", "backend"},
		Body: "## Go\n\n" +
			"- Run `gofmt` on edited Go files before finishing.\n" +
			"- Keep package APIs small and return contextual errors instead of swallowing failures.\n" +
			"- Use table-driven tests for branching behavior.\n" +
			"- Verify changes with `go test ./...` when tests are available.\n",
	},
	"python": {
		Name:        "python",
		Description: "Python project conventions for coding agents.",
		Version:     "0.1.0",
		Tags:        []string{"python", "backend"},
		Body: `## Python

- Prefer virtual environments and avoid committing generated dependency folders.
- Keep formatting, linting, and test commands aligned with the project's existing tooling.
- Add type hints where they clarify public interfaces or complex data shapes.
- Verify behavior with the narrowest relevant test command first, then broader suites when needed.
`,
	},
}

func Init(names []string) (Config, error) {
	if err := validateSnippetNames(names); err != nil {
		return Config{}, err
	}
	cfg := Config{Snippets: uniqueSorted(names)}
	if err := WriteConfig(ConfigFile, cfg); err != nil {
		return Config{}, err
	}
	if err := UpdateAgentsFile(AgentsFile, cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func Add(names []string) error {
	if err := validateSnippetNames(names); err != nil {
		return err
	}
	cfg, err := ReadConfig(ConfigFile)
	if err != nil {
		return err
	}
	cfg.Snippets = uniqueSorted(append(cfg.Snippets, names...))
	if err := WriteConfig(ConfigFile, cfg); err != nil {
		return err
	}
	return UpdateAgentsFile(AgentsFile, cfg)
}

func Remove(names []string) error {
	remove := map[string]bool{}
	for _, name := range names {
		remove[name] = true
	}

	cfg, err := ReadConfig(ConfigFile)
	if err != nil {
		return err
	}
	var next []string
	for _, name := range cfg.Snippets {
		if !remove[name] {
			next = append(next, name)
		}
	}
	cfg.Snippets = uniqueSorted(next)
	if err := WriteConfig(ConfigFile, cfg); err != nil {
		return err
	}
	return UpdateAgentsFile(AgentsFile, cfg)
}

func Update() error {
	cfg, err := ReadConfig(ConfigFile)
	if err != nil {
		return err
	}
	if err := validateSnippetNames(cfg.Snippets); err != nil {
		return err
	}
	return UpdateAgentsFile(AgentsFile, cfg)
}

func ReadConfig(path string) (Config, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) || os.IsNotExist(err) {
			return Config{}, fmt.Errorf("%s not found; run `agent-rules-pack init` first", path)
		}
		return Config{}, err
	}

	cfg := Config{}
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}
	cfg.Snippets = uniqueSorted(cfg.Snippets)
	return cfg, nil
}

func WriteConfig(path string, cfg Config) error {
	data, err := yaml.Marshal(Config{Snippets: uniqueSorted(cfg.Snippets)})
	if err != nil {
		return err
	}
	header := []byte("# Agent Rules Pack project configuration\n")
	return os.WriteFile(path, append(header, data...), 0644)
}

func UpdateAgentsFile(path string, cfg Config) error {
	existing, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}

	block, err := RenderManagedBlock(cfg)
	if err != nil {
		return err
	}
	next := ReplaceManagedBlock(string(existing), block)
	return os.WriteFile(path, []byte(next), 0644)
}

func RenderManagedBlock(cfg Config) (string, error) {
	var b strings.Builder
	b.WriteString(StartMarker)
	b.WriteString("\n")
	b.WriteString("# AGENTS.md\n\n")
	b.WriteString("This managed section is generated by `agent-rules-pack`. Edit snippets or `.agents.yml`, then run `agent-rules-pack update`.\n\n")
	for _, name := range uniqueSorted(cfg.Snippets) {
		snippet, err := GetSnippet(name)
		if err != nil {
			return "", err
		}
		b.WriteString(strings.TrimSpace(snippet.Body))
		b.WriteString("\n\n")
	}
	b.WriteString(EndMarker)
	b.WriteString("\n")
	return b.String(), nil
}

func ReplaceManagedBlock(existing, block string) string {
	if strings.TrimSpace(existing) == "" {
		return block
	}

	start := strings.Index(existing, StartMarker)
	end := strings.Index(existing, EndMarker)
	if start >= 0 && end >= start {
		end += len(EndMarker)
		next := existing[:start] + strings.TrimRight(block, "\n") + existing[end:]
		if !strings.HasSuffix(next, "\n") {
			next += "\n"
		}
		return next
	}

	prefix := strings.TrimRight(existing, "\n")
	return prefix + "\n\n" + block
}

func GetSnippet(name string) (Snippet, error) {
	if snippet, ok := builtinSnippets[name]; ok {
		return snippet, nil
	}
	if snippet, ok := readLocalSnippet(name); ok {
		return snippet, nil
	}
	return Snippet{}, unknownSnippetError(name)
}

func ListSnippets() []Snippet {
	names := allSnippetNames()
	out := make([]Snippet, 0, len(names))
	for _, name := range names {
		snippet, err := GetSnippet(name)
		if err == nil {
			out = append(out, snippet)
		}
	}
	return out
}

func SearchSnippets(query string) []Snippet {
	query = strings.ToLower(query)
	var out []Snippet
	for _, snippet := range ListSnippets() {
		haystack := strings.ToLower(strings.Join([]string{
			snippet.Name,
			snippet.Description,
			strings.Join(snippet.Tags, " "),
		}, " "))
		if strings.Contains(haystack, query) {
			out = append(out, snippet)
		}
	}
	return out
}

func validateSnippetNames(names []string) error {
	for _, name := range names {
		if _, err := GetSnippet(name); err != nil {
			return err
		}
	}
	return nil
}

func readLocalSnippet(name string) (Snippet, bool) {
	path := filepath.Join(SnippetDir(), name+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return Snippet{}, false
	}
	snippet := parseSnippetDocument(name, path, string(data))
	return snippet, true
}

func SnippetDir() string {
	if dataHome := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); dataHome != "" {
		return filepath.Join(dataHome, "agent-rules-pack", "snippets")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".local", "share", "agent-rules-pack", "snippets")
	}
	return filepath.Join(home, ".local", "share", "agent-rules-pack", "snippets")
}

func parseSnippetDocument(name, path, data string) Snippet {
	snippet := Snippet{
		Name:        name,
		Description: "Local snippet from " + path,
		Version:     "local",
		Tags:        []string{"local"},
		Body:        data,
	}
	if !strings.HasPrefix(data, "---\n") {
		return snippet
	}

	parts := strings.SplitN(strings.TrimPrefix(data, "---\n"), "\n---\n", 2)
	if len(parts) != 2 {
		return snippet
	}
	var meta struct {
		Name         string   `yaml:"name"`
		Description  string   `yaml:"description"`
		Version      string   `yaml:"version"`
		Tags         []string `yaml:"tags"`
		Dependencies []string `yaml:"dependencies"`
	}
	if err := yaml.Unmarshal([]byte(parts[0]), &meta); err != nil {
		return snippet
	}
	if meta.Name != "" {
		snippet.Name = meta.Name
	}
	if meta.Description != "" {
		snippet.Description = meta.Description
	}
	if meta.Version != "" {
		snippet.Version = meta.Version
	}
	if len(meta.Tags) > 0 {
		snippet.Tags = meta.Tags
	}
	snippet.Dependencies = meta.Dependencies
	snippet.Body = strings.TrimLeft(parts[1], "\n")
	return snippet
}

func allSnippetNames() []string {
	names := make([]string, 0, len(builtinSnippets))
	for name := range builtinSnippets {
		names = append(names, name)
	}

	matches, _ := filepath.Glob(filepath.Join(SnippetDir(), "*.md"))
	for _, match := range matches {
		name := strings.TrimSuffix(filepath.Base(match), ".md")
		if _, exists := builtinSnippets[name]; !exists {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

func uniqueSorted(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func unknownSnippetError(name string) error {
	return fmt.Errorf("unknown snippet %q; run `agent-rules-pack list` to see available snippets", name)
}
