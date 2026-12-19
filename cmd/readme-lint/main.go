package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/nikolaydubina/go-recipes/pkg/readme"
)

func main() {
	root := flag.String("root", "", "directory used to resolve relative image paths (default: directory of each README)")
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"README.md"}
	}

	failed := false
	opts := readme.Options{RootDir: *root}
	for _, path := range paths {
		issues, err := readme.LintFile(path, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			failed = true
			continue
		}
		for _, issue := range issues {
			fmt.Printf("%s:%d: [%s] %s\n", path, issue.Line, issue.Rule, issue.Message)
		}
		if len(issues) > 0 {
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}
