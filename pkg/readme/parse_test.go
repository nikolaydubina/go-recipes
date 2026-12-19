package readme

import (
	"strings"
	"testing"
)

const validDoc = `<h1 align="center">Go Recipes</h1>

## Contents

 - Test
   + [ Make tests fast with ` + "`gotestsum`" + `](#-make-tests-fast-with-gotestsum)
   + [ :gift: New test tool](#-gift-new-test-tool)

 - Guides
   + [ Go 101](#guides)

## Test

### [⏫](#contents) Make tests fast with [gotestsum](https://github.com/gotestyourself/gotestsum)

Runs tests quickly. — [@gotestyourself](https://github.com/gotestyourself)

` + "```" + `
go test ./...
` + "```" + `

<div align="center"><img src="https://example.com/demo.png" style="margin: 8px; max-height: 640px;"></div>

Requirements
` + "```" + `
go install gotest.tools/gotestsum@latest
` + "```" + `

### [⏫](#contents) :gift: New test tool

A new testing tool.

## Guides

- [Go 101](https://go101.org/)
`

func TestParse(t *testing.T) {
	doc, issues := Parse(validDoc)
	if len(issues) != 0 {
		t.Fatalf("unexpected parse issues: %v", issues)
	}

	if doc.Contents == nil {
		t.Fatal("Contents is nil")
	}
	if len(doc.Contents.Groups) != 2 {
		t.Fatalf("got %d Contents groups, want 2", len(doc.Contents.Groups))
	}
	if got := doc.Contents.Groups[0].Title; got != "Test" {
		t.Errorf("first Contents group = %q, want Test", got)
	}
	if got := len(doc.Contents.Groups[0].Entries); got != 2 {
		t.Fatalf("first Contents group has %d entries, want 2", got)
	}
	if got := doc.Contents.Groups[0].Entries[1].Anchor; got != "-gift-new-test-tool" {
		t.Errorf("gift anchor = %q", got)
	}

	if len(doc.Sections) != 2 {
		t.Fatalf("got %d sections, want 2", len(doc.Sections))
	}
	sec := doc.Sections[0]
	if got := len(sec.Entries); got != 2 {
		t.Fatalf("got %d entries, want 2", got)
	}

	first := sec.Entries[0]
	if first.Title != "Make tests fast" || first.Name != "gotestsum" || first.URL != "https://github.com/gotestyourself/gotestsum" {
		t.Errorf("unexpected first entry: %+v", first)
	}
	if first.Summary != "Make tests fast with `gotestsum`" {
		t.Errorf("summary = %q", first.Summary)
	}
	if first.Anchor != "-make-tests-fast-with-gotestsum" {
		t.Errorf("anchor = %q", first.Anchor)
	}
	if !strings.HasPrefix(first.Desc, "Runs tests quickly.") {
		t.Errorf("description = %q", first.Desc)
	}
	if len(first.Images) != 1 || first.Images[0].Src != "https://example.com/demo.png" || !first.Images[0].Wrapped {
		t.Errorf("unexpected images: %+v", first.Images)
	}

	second := sec.Entries[1]
	if !second.Gift || second.Title != "New test tool" || second.Desc != "A new testing tool." {
		t.Errorf("unexpected second entry: %+v", second)
	}

	if got := len(doc.Sections[1].Links); got != 1 {
		t.Fatalf("got %d links, want 1", got)
	}
}

func TestParseIgnoresHeadingsInCodeBlocks(t *testing.T) {
	src := `## Contents

 - Test
   + [ Tool](#-tool)

## Test

### [⏫](#contents) Tool

Description.

` + "```" + `
## Not a section

### [⏫](#contents) Not an entry
` + "```" + `
`
	doc, issues := Parse(src)
	if len(issues) != 0 {
		t.Fatalf("unexpected parse issues: %v", issues)
	}
	if len(doc.Sections) != 1 {
		t.Fatalf("got %d sections, want 1", len(doc.Sections))
	}
	if got := len(doc.Sections[0].Entries); got != 1 {
		t.Fatalf("got %d entries, want 1", got)
	}
}

func TestAnchor(t *testing.T) {
	tests := []struct {
		summary string
		want    string
	}{
		{"Browse coverage with `gocov-html`", "-browse-coverage-with-gocov-html"},
		{":gift: Debug with `Differential Coverage`", "-gift-debug-with-differential-coverage"},
		{"Summarize `go test` with `tparse`", "-summarize-go-test-with-tparse"},
		{"Make graph of function calls in package with `go-callvis`", "-make-graph-of-function-calls-in-package-with-go-callvis"},
	}
	for _, tt := range tests {
		if got := Anchor(tt.summary); got != tt.want {
			t.Errorf("Anchor(%q) = %q, want %q", tt.summary, got, tt.want)
		}
	}
}
