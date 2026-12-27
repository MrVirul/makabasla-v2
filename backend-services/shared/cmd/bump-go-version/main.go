package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	composeRe    = regexp.MustCompile(`GO_VERSION=\d+\.\d+(?:\.\d+)?-alpine`)
	goModRe      = regexp.MustCompile(`(?m)^go \d+\.\d+(?:\.\d+)?`)
	dockerfileRe = regexp.MustCompile(`golang:\d+\.\d+(?:\.\d+)?-alpine`)
)

func main() {
	root := flag.String("root", ".", "Repository root directory")
	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: bump-go-version [-root dir] <new-version>")
		os.Exit(2)
	}

	updated, err := updateGoVersion(*root, flag.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	for _, rel := range updated {
		fmt.Printf("Updated %s\n", rel)
	}
}

func updateGoVersion(rootDir, newVersion string) ([]string, error) {
	var updated []string
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "frontend", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}

		var re *regexp.Regexp
		var repl string
		name := d.Name()

		switch {
		case strings.HasPrefix(name, "compose.y") && (strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")):
			re = composeRe
			repl = fmt.Sprintf("GO_VERSION=%s-alpine", newVersion)
		case name == "go.mod":
			re = goModRe
			repl = fmt.Sprintf("go %s", newVersion)
		case name == "Dockerfile" || strings.HasPrefix(name, "Dockerfile."):
			re = dockerfileRe
			repl = fmt.Sprintf("golang:%s-alpine", newVersion)
		default:
			return nil
		}

		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		content := string(raw)
		replaced := re.ReplaceAllString(content, repl)
		if replaced == content {
			return nil
		}

		if writeErr := os.WriteFile(path, []byte(replaced), 0o644); writeErr != nil {
			return writeErr
		}
		rel, _ := filepath.Rel(rootDir, path)
		updated = append(updated, rel)
		return nil
	})
	return updated, err
}
