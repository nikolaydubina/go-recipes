package readme

import (
	"fmt"
	"strings"
)

type Issue struct {
	Line    int
	Rule    string
	Message string
}

func (i Issue) String() string {
	if i.Line > 0 {
		return fmt.Sprintf("%d: [%s] %s", i.Line, i.Rule, i.Message)
	}
	return fmt.Sprintf("[%s] %s", i.Rule, i.Message)
}

type Document struct {
	Source   string
	Contents *Contents
	Sections []*Section

	lines    []string
	codeMask []bool
}

type Contents struct {
	Line   int
	Groups []*ContentsGroup
}

type ContentsGroup struct {
	Title   string
	Line    int
	Entries []*ContentsEntry
}

type ContentsEntry struct {
	Title  string
	Anchor string
	Line   int
}

type Section struct {
	Title   string
	Line    int
	Entries []*Entry
	Links   []*Link
}

type Link struct {
	Title string
	URL   string
	Line  int
}

type Entry struct {
	Line     int
	Heading  string
	Title    string
	Name     string
	URL      string
	Gift     bool
	Summary  string
	Anchor   string
	Desc     string
	DescLine int
	Images   []Image
}

type Image struct {
	Src     string
	Style   string
	Line    int
	Wrapped bool
}

type Options struct {
	RootDir           string // for relative image paths (empty disables file checks)
	MaxBytes          int
	MaxDescriptionLen int
	MaxTitleLen       int
	MaxImageBytes     int64
}

const (
	DefaultMaxBytes          = 256 << 10
	DefaultMaxDescriptionLen = 1000
	DefaultMaxTitleLen       = 120
	DefaultMaxImageBytes     = 3 << 20
)

func (o Options) withDefaults() Options {
	if o.MaxBytes <= 0 {
		o.MaxBytes = DefaultMaxBytes
	}
	if o.MaxDescriptionLen <= 0 {
		o.MaxDescriptionLen = DefaultMaxDescriptionLen
	}
	if o.MaxTitleLen <= 0 {
		o.MaxTitleLen = DefaultMaxTitleLen
	}
	if o.MaxImageBytes <= 0 {
		o.MaxImageBytes = DefaultMaxImageBytes
	}
	return o
}

func splitLines(src string) []string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	return strings.Split(src, "\n")
}
