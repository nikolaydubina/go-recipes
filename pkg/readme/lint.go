package readme

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

var authorEndRe = regexp.MustCompile(`\.\s+—\s+\S`)

func Lint(src string, opts Options) []Issue {
	doc, issues := Parse(src)
	issues = append(issues, Validate(doc, opts)...)
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].Line != issues[j].Line {
			return issues[i].Line < issues[j].Line
		}
		if issues[i].Rule != issues[j].Rule {
			return issues[i].Rule < issues[j].Rule
		}
		return issues[i].Message < issues[j].Message
	})
	return issues
}

func LintFile(path string, opts Options) ([]Issue, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if opts.RootDir == "" {
		opts.RootDir = filepath.Dir(path)
	}
	return Lint(string(b), opts), nil
}

func Validate(doc *Document, opts Options) []Issue {
	if doc == nil {
		return nil
	}
	opts = opts.withDefaults()
	var issues []Issue

	if len(doc.Source) > opts.MaxBytes {
		issues = append(issues, Issue{Line: 1, Rule: "size/readme", Message: fmt.Sprintf("README is %d bytes, limit is %d", len(doc.Source), opts.MaxBytes)})
	}

	issues = append(issues, validateLines(doc)...)
	issues = append(issues, validateSummary(doc)...)
	issues = append(issues, validateTitles(doc)...)
	issues = append(issues, validateEntries(doc, opts)...)

	return issues
}

func validateLines(doc *Document) []Issue {
	var issues []Issue
	for i, line := range doc.lines {
		if doc.codeMask[i] || line == "" {
			continue
		}
		if strings.Contains(line, "\t") {
			issues = append(issues, Issue{Line: i + 1, Rule: "text/tab", Message: "tab character outside code block"})
		}
		if strings.TrimRight(line, " \t") != line {
			issues = append(issues, Issue{Line: i + 1, Rule: "text/trailing-space", Message: "trailing whitespace"})
		}
	}
	return issues
}

func validateSummary(doc *Document) []Issue {
	var issues []Issue
	if doc.Contents == nil {
		issues = append(issues, Issue{Line: 1, Rule: "summary/contents", Message: `missing "## Contents" section`})
		return issues
	}

	contents := doc.Contents
	groups := contents.Groups
	sections := doc.Sections
	total := len(groups)
	if len(sections) > total {
		total = len(sections)
	}

	for i := 0; i < total; i++ {
		switch {
		case i >= len(groups):
			sec := sections[i]
			issues = append(issues, Issue{Line: sec.Line, Rule: "summary/missing-section", Message: fmt.Sprintf("section %q is missing from Contents", sec.Title)})
		case i >= len(sections):
			group := groups[i]
			issues = append(issues, Issue{Line: group.Line, Rule: "summary/extra-section", Message: fmt.Sprintf("Contents section %q has no matching section heading", group.Title)})
		default:
			group := groups[i]
			sec := sections[i]
			if group.Title != sec.Title {
				issues = append(issues, Issue{Line: group.Line, Rule: "summary/section-mismatch", Message: fmt.Sprintf("Contents section %q does not match document section %q", group.Title, sec.Title)})
				continue
			}
			issues = append(issues, validateGroupEntries(group, sec)...)
		}
	}
	return issues
}

func validateGroupEntries(group *ContentsGroup, sec *Section) []Issue {
	var issues []Issue

	if len(sec.Entries) > 0 {
		if len(group.Entries) != len(sec.Entries) {
			issues = append(issues, Issue{
				Line:    group.Line,
				Rule:    "summary/entry-count",
				Message: fmt.Sprintf("Contents lists %d entries for %q, document has %d", len(group.Entries), sec.Title, len(sec.Entries)),
			})
		}
		for i := 0; i < len(group.Entries) && i < len(sec.Entries); i++ {
			ce := group.Entries[i]
			e := sec.Entries[i]
			if ce.Title != e.Summary {
				issues = append(issues, Issue{
					Line:    ce.Line,
					Rule:    "summary/title-mismatch",
					Message: fmt.Sprintf("Contents entry %q does not match heading %q", ce.Title, e.Summary),
				})
			}
			if ce.Anchor != e.Anchor {
				issues = append(issues, Issue{
					Line:    ce.Line,
					Rule:    "summary/anchor-mismatch",
					Message: fmt.Sprintf("Contents anchor #%s should be #%s", ce.Anchor, e.Anchor),
				})
			}
		}
		return issues
	}

	if len(sec.Links) > 0 {
		if len(group.Entries) != len(sec.Links) {
			issues = append(issues, Issue{
				Line:    group.Line,
				Rule:    "summary/entry-count",
				Message: fmt.Sprintf("Contents lists %d entries for %q, document has %d links", len(group.Entries), sec.Title, len(sec.Links)),
			})
		}
		wantAnchor := sectionAnchor(sec.Title)
		for i := 0; i < len(group.Entries) && i < len(sec.Links); i++ {
			ce := group.Entries[i]
			link := sec.Links[i]
			if ce.Title != link.Title {
				issues = append(issues, Issue{
					Line:    ce.Line,
					Rule:    "summary/title-mismatch",
					Message: fmt.Sprintf("Contents entry %q does not match list link %q", ce.Title, link.Title),
				})
			}
			if ce.Anchor != wantAnchor {
				issues = append(issues, Issue{
					Line:    ce.Line,
					Rule:    "summary/anchor-mismatch",
					Message: fmt.Sprintf("Contents anchor #%s should be #%s", ce.Anchor, wantAnchor),
				})
			}
		}
		return issues
	}

	if len(group.Entries) > 0 {
		issues = append(issues, Issue{
			Line:    group.Line,
			Rule:    "summary/entry-count",
			Message: fmt.Sprintf("Contents lists %d entries for empty section %q", len(group.Entries), sec.Title),
		})
	}
	return issues
}

func validateTitles(doc *Document) []Issue {
	var issues []Issue

	entryAnchors := map[string]int{}
	sectionAnchors := map[string]int{}

	for _, sec := range doc.Sections {
		issues = append(issues, validateTitleText(sec.Title, sec.Line)...)

		anchor := sectionAnchor(sec.Title)
		if first, ok := sectionAnchors[anchor]; ok {
			issues = append(issues, Issue{Line: sec.Line, Rule: "title/duplicate-anchor", Message: fmt.Sprintf("section anchor #%s duplicates line %d", anchor, first)})
		} else {
			sectionAnchors[anchor] = sec.Line
		}

		for _, e := range sec.Entries {
			issues = append(issues, validateTitleText(e.Title, e.Line)...)
			if e.Name != "" {
				if strings.TrimSpace(e.Name) != e.Name || strings.Contains(e.Name, "  ") {
					issues = append(issues, Issue{Line: e.Line, Rule: "title/whitespace", Message: "project name has leading, trailing, or repeated whitespace"})
				}
				if !strings.HasPrefix(e.URL, "https://") && !strings.HasPrefix(e.URL, "http://") {
					issues = append(issues, Issue{Line: e.Line, Rule: "title/url", Message: fmt.Sprintf("project link %q must be an http(s) URL", e.URL)})
				}
			}
			if first, ok := entryAnchors[e.Anchor]; ok {
				issues = append(issues, Issue{Line: e.Line, Rule: "title/duplicate-anchor", Message: fmt.Sprintf("entry anchor #%s duplicates line %d", e.Anchor, first)})
			} else {
				entryAnchors[e.Anchor] = e.Line
			}
		}
	}
	return issues
}

func validateTitleText(title string, line int) []Issue {
	var issues []Issue
	if strings.TrimSpace(title) == "" {
		issues = append(issues, Issue{Line: line, Rule: "title/empty", Message: "title is empty"})
		return issues
	}
	if strings.HasSuffix(title, ".") {
		issues = append(issues, Issue{Line: line, Rule: "title/period", Message: fmt.Sprintf("title %q ends with period", title)})
	}
	if strings.TrimSpace(title) != title || strings.Contains(title, "  ") {
		issues = append(issues, Issue{Line: line, Rule: "title/whitespace", Message: fmt.Sprintf("title %q has leading, trailing, or repeated whitespace", title)})
	}
	return issues
}

func validateEntries(doc *Document, opts Options) []Issue {
	var issues []Issue
	for _, sec := range doc.Sections {
		if len(sec.Entries) == 0 && len(sec.Links) == 0 {
			issues = append(issues, Issue{Line: sec.Line, Rule: "structure/empty-section", Message: fmt.Sprintf("section %q has no entries or links", sec.Title)})
		}
		if len(sec.Entries) > 0 && len(sec.Links) > 0 {
			issues = append(issues, Issue{Line: sec.Line, Rule: "structure/mixed-section", Message: fmt.Sprintf("section %q mixes entries and list links", sec.Title)})
		}

		for _, e := range sec.Entries {
			rendered := e.Title
			if e.Name != "" {
				rendered += " with " + e.Name
			}
			if n := utf8.RuneCountInString(rendered); n > opts.MaxTitleLen {
				issues = append(issues, Issue{Line: e.Line, Rule: "size/title", Message: fmt.Sprintf("title is %d characters, limit is %d", n, opts.MaxTitleLen)})
			}

			switch {
			case e.Desc == "":
				issues = append(issues, Issue{Line: e.Line, Rule: "text/description-empty", Message: "entry has no description"})
			default:
				if n := utf8.RuneCountInString(e.Desc); n > opts.MaxDescriptionLen {
					issues = append(issues, Issue{Line: e.DescLine, Rule: "size/description", Message: fmt.Sprintf("description is %d characters, limit is %d", n, opts.MaxDescriptionLen)})
				}
				if !strings.HasSuffix(e.Desc, ".") && !authorEndRe.MatchString(e.Desc) {
					issues = append(issues, Issue{Line: e.DescLine, Rule: "text/description-period", Message: "description should end with a period"})
				}
			}

			for _, img := range e.Images {
				issues = append(issues, validateImage(img, opts)...)
			}
		}
	}
	return issues
}

func validateImage(img Image, opts Options) []Issue {
	var issues []Issue
	if img.Src == "" {
		issues = append(issues, Issue{Line: img.Line, Rule: "media/image-src", Message: "img tag has no src"})
	}
	if !strings.Contains(img.Style, "margin: 8px") || !strings.Contains(img.Style, "max-height: 640px") {
		issues = append(issues, Issue{Line: img.Line, Rule: "media/image-style", Message: `img tag must use style="margin: 8px; max-height: 640px;"`})
	}
	if !img.Wrapped {
		issues = append(issues, Issue{Line: img.Line, Rule: "media/image-wrapper", Message: `<img> must be wrapped in <div align="center">...</div>`})
	}

	if img.Src == "" || strings.HasPrefix(img.Src, "http://") || strings.HasPrefix(img.Src, "https://") || strings.HasPrefix(img.Src, "//") || opts.RootDir == "" {
		return issues
	}

	local := strings.TrimPrefix(img.Src, "./")
	info, err := os.Stat(filepath.Join(opts.RootDir, local))
	if err != nil {
		issues = append(issues, Issue{Line: img.Line, Rule: "media/image-missing", Message: fmt.Sprintf("local image %q not found", img.Src)})
		return issues
	}
	if info.Size() > opts.MaxImageBytes {
		issues = append(issues, Issue{Line: img.Line, Rule: "size/image", Message: fmt.Sprintf("image %q is %d bytes, limit is %d", img.Src, info.Size(), opts.MaxImageBytes)})
	}
	return issues
}
