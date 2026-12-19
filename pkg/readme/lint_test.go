package readme

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hasRule(issues []Issue, rule string) bool {
	for _, issue := range issues {
		if issue.Rule == rule {
			return true
		}
	}
	return false
}

func TestLintValidDocument(t *testing.T) {
	if issues := Lint(validDoc, Options{}); len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
}

func TestLintRules(t *testing.T) {
	tests := []struct {
		name string
		src  string
		opts Options
		rule string
	}{
		{
			name: "summary title mismatch",
			src:  strings.Replace(validDoc, "Make tests fast with `gotestsum`", "Make tests slow with `gotestsum`", 1),
			rule: "summary/title-mismatch",
		},
		{
			name: "summary anchor mismatch",
			src:  strings.Replace(validDoc, "#-make-tests-fast-with-gotestsum", "#wrong", 1),
			rule: "summary/anchor-mismatch",
		},
		{
			name: "summary entry count",
			src:  strings.Replace(validDoc, "   + [ :gift: New test tool](#-gift-new-test-tool)\n", "", 1),
			rule: "summary/entry-count",
		},
		{
			name: "summary section mismatch",
			src:  strings.Replace(validDoc, " - Guides", " - Guide", 1),
			rule: "summary/section-mismatch",
		},
		{
			name: "summary missing section",
			src:  strings.Replace(validDoc, " - Guides\n   + [ Go 101](#guides)\n", "", 1),
			rule: "summary/missing-section",
		},
		{
			name: "summary extra section",
			src:  strings.Replace(validDoc, "   + [ Go 101](#guides)\n", "   + [ Go 101](#guides)\n\n - Extra\n   + [ X](#x)\n", 1),
			rule: "summary/extra-section",
		},
		{
			name: "summary format",
			src:  strings.Replace(validDoc, "   + [ Go 101](#guides)", "   + broken", 1),
			rule: "summary/format",
		},
		{
			name: "title period",
			src:  strings.Replace(validDoc, "## Test\n", "## Test.\n", 1),
			rule: "title/period",
		},
		{
			name: "title empty",
			src:  strings.Replace(validDoc, "### [⏫](#contents) :gift: New test tool", "### [⏫](#contents) ", 1),
			rule: "title/empty",
		},
		{
			name: "heading format",
			src:  strings.Replace(validDoc, "### [⏫](#contents) :gift: New test tool", "### [X](#contents) :gift: New test tool", 1),
			rule: "heading/format",
		},
		{
			name: "gift marker misplaced",
			src:  strings.Replace(validDoc, "### [⏫](#contents) :gift: New test tool", "### [⏫](#contents) New test tool :gift:", 1),
			rule: "title/gift",
		},
		{
			name: "title whitespace",
			src:  strings.Replace(validDoc, "## Test\n", "##  Test\n", 1),
			rule: "title/whitespace",
		},
		{
			name: "url scheme",
			src:  strings.Replace(validDoc, "https://github.com/gotestyourself/gotestsum", "ftp://example.com", 1),
			rule: "title/url",
		},
		{
			name: "description empty",
			src:  strings.Replace(validDoc, "\nA new testing tool.\n", "\n", 1),
			rule: "text/description-empty",
		},
		{
			name: "description period",
			src:  strings.Replace(validDoc, "A new testing tool.", "A new testing tool", 1),
			rule: "text/description-period",
		},
		{
			name: "description size",
			src:  validDoc,
			opts: Options{MaxDescriptionLen: 5},
			rule: "size/description",
		},
		{
			name: "title size",
			src:  validDoc,
			opts: Options{MaxTitleLen: 5},
			rule: "size/title",
		},
		{
			name: "readme size",
			src:  validDoc,
			opts: Options{MaxBytes: 10},
			rule: "size/readme",
		},
		{
			name: "image style",
			src:  strings.Replace(validDoc, "max-height: 640px", "max-height: 100px", 1),
			rule: "media/image-style",
		},
		{
			name: "image wrapper",
			src:  strings.Replace(validDoc, `<div align="center"><img src="https://example.com/demo.png" style="margin: 8px; max-height: 640px;"></div>`, `<img src="https://example.com/demo.png" style="margin: 8px; max-height: 640px;">`, 1),
			rule: "media/image-wrapper",
		},
		{
			name: "image src",
			src:  strings.Replace(validDoc, `src="https://example.com/demo.png" `, ``, 1),
			rule: "media/image-src",
		},
		{
			name: "code fence inline",
			src:  strings.Replace(validDoc, "go test ./...\n```", "go test ./...```", 1),
			rule: "text/code-fence",
		},
		{
			name: "code fence unclosed",
			src:  strings.Replace(validDoc, "go install gotest.tools/gotestsum@latest\n```", "go install gotest.tools/gotestsum@latest\n", 1),
			rule: "text/code-fence",
		},
		{
			name: "tab outside code",
			src:  strings.Replace(validDoc, "A new testing tool.", "A\tnew testing tool.", 1),
			rule: "text/tab",
		},
		{
			name: "trailing space",
			src:  strings.Replace(validDoc, "A new testing tool.", "A new testing tool. ", 1),
			rule: "text/trailing-space",
		},
		{
			name: "empty section",
			src:  strings.Replace(validDoc, " - Guides\n   + [ Go 101](#guides)\n", " - Guides\n   + [ Go 101](#guides)\n\n - Empty\n", 1) + "\n## Empty\n",
			rule: "structure/empty-section",
		},
		{
			name: "mixed section",
			src:  strings.Replace(validDoc, "## Test\n\n", "## Test\n\n- [Link](https://example.com)\n\n", 1),
			rule: "structure/mixed-section",
		},
		{
			name: "unexpected line",
			src:  strings.Replace(validDoc, "## Test\n\n", "## Test\n\nstray text\n\n", 1),
			rule: "structure/unexpected-line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues := Lint(tt.src, tt.opts)
			if !hasRule(issues, tt.rule) {
				t.Fatalf("expected rule %q, got %v", tt.rule, issues)
			}
		})
	}
}

func TestLintDuplicateAnchor(t *testing.T) {
	src := strings.Replace(validDoc, "### [⏫](#contents) :gift: New test tool\n\nA new testing tool.", "### [⏫](#contents) Make tests fast with [gotestsum](https://github.com/gotestyourself/gotestsum)\n\nA new testing tool.", 1)
	issues := Lint(src, Options{})
	if !hasRule(issues, "title/duplicate-anchor") {
		t.Fatalf("expected duplicate anchor issue, got %v", issues)
	}
}

func TestLintLocalImages(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "img"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "img", "pic.png"), []byte("1234567890"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := strings.Replace(validDoc, "https://example.com/demo.png", "./img/pic.png", 1)

	if issues := Lint(src, Options{RootDir: root}); len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}

	issues := Lint(src, Options{RootDir: root, MaxImageBytes: 5})
	if !hasRule(issues, "size/image") {
		t.Fatalf("expected image size issue, got %v", issues)
	}

	missing := strings.Replace(src, "./img/pic.png", "./img/missing.png", 1)
	issues = Lint(missing, Options{RootDir: root})
	if !hasRule(issues, "media/image-missing") {
		t.Fatalf("expected missing image issue, got %v", issues)
	}
}

func TestLintRepositoryReadme(t *testing.T) {
	issues, err := LintFile("../../README.md", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		for _, issue := range issues {
			t.Log(issue)
		}
		t.Fatalf("README has %d issues", len(issues))
	}
}
