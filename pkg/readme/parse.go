package readme

import (
	"regexp"
	"strings"
	"unicode"
)

const (
	backLink   = "[⏫](#contents)"
	giftPrefix = ":gift: "
)

var (
	contentsGroupRe = regexp.MustCompile(`^ - (.+)$`)
	contentsEntryRe = regexp.MustCompile(`^   \+ \[ (.+)\]\(#(.*)\)$`)
	listLinkRe      = regexp.MustCompile(`^- \[(.+)\]\((.+)\)$`)
	projectLinkRe   = regexp.MustCompile(`^(.*) with \[([^\]]+)\]\(([^)]+)\)$`)
	imageTagRe      = regexp.MustCompile(`<img\b[^>]*>`)
	attrRe          = regexp.MustCompile(`([a-zA-Z_:][-a-zA-Z0-9_:.]*)="([^"]*)"`)
)

// Parse reads a README into a Document. It is tolerant of malformed input and
// returns parse issues alongside the partial document.
func Parse(src string) (*Document, []Issue) {
	lines := splitLines(src)
	mask, issues := maskCode(lines)
	doc := &Document{
		Source:   src,
		lines:    lines,
		codeMask: mask,
	}

	var (
		contents       *Contents
		currentGroup   *ContentsGroup
		currentSection *Section
		currentEntry   *Entry
		bodyStart      int
		inContents     bool
	)

	finalizeEntry := func(end int) {
		if currentEntry == nil {
			return
		}
		parseEntryBody(currentEntry, lines, mask, bodyStart, end)
		currentEntry = nil
	}

	for i, line := range lines {
		if mask[i] {
			continue
		}

		switch {
		case strings.HasPrefix(line, "### "):
			if inContents {
				issues = append(issues, Issue{Line: i + 1, Rule: "structure/unexpected-heading", Message: "entry heading inside Contents"})
				continue
			}
			if currentSection == nil {
				issues = append(issues, Issue{Line: i + 1, Rule: "structure/entry-outside-section", Message: "entry heading outside of a section"})
				continue
			}
			finalizeEntry(i)
			entry, entryIssues := parseHeading(line, i+1)
			issues = append(issues, entryIssues...)
			currentSection.Entries = append(currentSection.Entries, entry)
			currentEntry = entry
			bodyStart = i + 1

		case strings.HasPrefix(line, "## "):
			finalizeEntry(i)
			currentSection = nil
			currentEntry = nil
			title := strings.TrimPrefix(line, "## ")
			if title == "Contents" {
				inContents = true
				if contents != nil {
					issues = append(issues, Issue{Line: i + 1, Rule: "summary/duplicate", Message: `duplicate "## Contents" section`})
					continue
				}
				contents = &Contents{Line: i + 1}
				doc.Contents = contents
				continue
			}
			inContents = false
			currentGroup = nil
			section := &Section{Title: title, Line: i + 1}
			doc.Sections = append(doc.Sections, section)
			currentSection = section

		case inContents:
			if strings.TrimSpace(line) == "" {
				continue
			}
			if m := contentsGroupRe.FindStringSubmatch(line); m != nil {
				currentGroup = &ContentsGroup{Title: m[1], Line: i + 1}
				contents.Groups = append(contents.Groups, currentGroup)
				continue
			}
			if m := contentsEntryRe.FindStringSubmatch(line); m != nil {
				if currentGroup == nil {
					issues = append(issues, Issue{Line: i + 1, Rule: "summary/format", Message: "Contents entry before any section"})
					continue
				}
				currentGroup.Entries = append(currentGroup.Entries, &ContentsEntry{Title: m[1], Anchor: m[2], Line: i + 1})
				continue
			}
			issues = append(issues, Issue{Line: i + 1, Rule: "summary/format", Message: "malformed Contents line"})

		case currentEntry != nil:
			// Entry body is parsed after its boundaries are known.

		case currentSection != nil:
			if strings.TrimSpace(line) == "" {
				continue
			}
			if m := listLinkRe.FindStringSubmatch(line); m != nil {
				currentSection.Links = append(currentSection.Links, &Link{Title: m[1], URL: m[2], Line: i + 1})
				continue
			}
			issues = append(issues, Issue{Line: i + 1, Rule: "structure/unexpected-line", Message: "unexpected line outside of an entry"})
		}
	}
	finalizeEntry(len(lines))

	return doc, issues
}

func maskCode(lines []string) ([]bool, []Issue) {
	mask := make([]bool, len(lines))
	var issues []Issue
	inCode := false
	openLine := 0
	for i, line := range lines {
		hasFence := strings.Contains(line, "```")
		startsFence := strings.HasPrefix(line, "```")

		if inCode {
			mask[i] = true
			if hasFence {
				if !startsFence {
					issues = append(issues, Issue{Line: i + 1, Rule: "text/code-fence", Message: "closing code fence must be on its own line"})
				}
				inCode = false
			}
			continue
		}

		if startsFence {
			mask[i] = true
			inCode = true
			openLine = i + 1
			continue
		}
		if hasFence {
			mask[i] = true
			issues = append(issues, Issue{Line: i + 1, Rule: "text/code-fence", Message: "code fence must start on its own line"})
		}
	}
	if inCode {
		issues = append(issues, Issue{Line: openLine, Rule: "text/code-fence", Message: "unclosed code fence"})
	}
	return mask, issues
}

func parseHeading(line string, lineNo int) (*Entry, []Issue) {
	e := &Entry{Line: lineNo, Heading: line}
	var issues []Issue

	text := strings.TrimPrefix(line, "### ")
	if !strings.HasPrefix(text, backLink) {
		issues = append(issues, Issue{Line: lineNo, Rule: "heading/format", Message: `entry heading must start with "### [⏫](#contents) "`})
	} else {
		rest := strings.TrimPrefix(text, backLink)
		switch {
		case rest == "":
			issues = append(issues, Issue{Line: lineNo, Rule: "heading/format", Message: "entry heading is missing title"})
			text = ""
		case !strings.HasPrefix(rest, " "):
			issues = append(issues, Issue{Line: lineNo, Rule: "heading/format", Message: "missing space after back-link"})
			text = rest
		default:
			text = rest[1:]
		}
	}

	if strings.HasPrefix(text, giftPrefix) {
		e.Gift = true
		text = strings.TrimPrefix(text, giftPrefix)
	}

	if m := projectLinkRe.FindStringSubmatch(text); m != nil {
		e.Title = m[1]
		e.Name = m[2]
		e.URL = m[3]
	} else {
		e.Title = text
	}

	if strings.Contains(e.Title, ":gift:") || strings.Contains(e.Name, ":gift:") {
		issues = append(issues, Issue{Line: lineNo, Rule: "title/gift", Message: `":gift:" marker must be at the start of heading`})
	}

	summary := e.Title
	if e.Name != "" {
		summary += " with `" + e.Name + "`"
	}
	if e.Gift {
		summary = giftPrefix + summary
	}
	e.Summary = summary
	e.Anchor = Anchor(summary)

	return e, issues
}

// Anchor returns the GitHub-style anchor produced by the README summary links.
func Anchor(summary string) string {
	s := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(summary, "`", "")))
	s = strings.ReplaceAll(s, " ", "-")

	var b strings.Builder
	b.WriteString("-")
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sectionAnchor(title string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(title)), " ", "-")
}

func parseEntryBody(e *Entry, lines []string, mask []bool, start, end int) {
	descStart := -1
	for i := start; i < end; i++ {
		if mask[i] || strings.TrimSpace(lines[i]) == "" {
			continue
		}
		descStart = i
		break
	}

	if descStart >= 0 {
		first := strings.TrimSpace(lines[descStart])
		if !strings.HasPrefix(first, "<div") && first != "Requirements" {
			var parts []string
			for i := descStart; i < end; i++ {
				if mask[i] {
					break
				}
				line := strings.TrimSpace(lines[i])
				if line == "" || line == "Requirements" || strings.HasPrefix(line, "<div") {
					break
				}
				parts = append(parts, line)
			}
			e.Desc = strings.Join(parts, " ")
			e.DescLine = descStart + 1
		}
	}

	for i := start; i < end; i++ {
		if mask[i] {
			continue
		}
		line := lines[i]
		for _, tag := range imageTagRe.FindAllString(line, -1) {
			img := Image{Line: i + 1}
			for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
				switch m[1] {
				case "src":
					img.Src = m[2]
				case "style":
					img.Style = m[2]
				}
			}
			trimmed := strings.TrimSpace(line)
			img.Wrapped = strings.HasPrefix(trimmed, `<div align="center">`) && strings.HasSuffix(trimmed, "</div>")
			e.Images = append(e.Images, img)
		}
	}
}
