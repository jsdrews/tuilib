package docsnippets

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var designStatus = regexp.MustCompile(`(?m)^Status: `)

// Docs returns the markdown files whose Go blocks must type-check: the guides
// and component pages, the agent rules and notes in .agents/, AGENTS.md and
// README.md. Design documents (a Status:
// line near the top) describe proposals, and CHANGELOG.md's "before" code is
// meant not to build, so both are out.
func Docs(root string) ([]string, error) {
	files := []string{"AGENTS.md", "README.md"}
	agents, err := filepath.Glob(filepath.Join(root, ".agents", "*.md"))
	if err != nil {
		return nil, err
	}
	rules, err := filepath.Glob(filepath.Join(root, ".agents", "rules", "*.md"))
	if err != nil {
		return nil, err
	}
	for _, p := range append(agents, rules...) {
		rel, _ := filepath.Rel(root, p)
		files = append(files, filepath.ToSlash(rel))
	}
	err = filepath.WalkDir(filepath.Join(root, "docs"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		head := strings.Join(strings.SplitN(string(b), "\n", 13)[:min(12, strings.Count(string(b), "\n"))], "\n")
		if !designStatus.MatchString(head) {
			rel, _ := filepath.Rel(root, p)
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	return files, err
}

func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestDocs(t *testing.T) {
	c := checker(t)
	root := repoRoot(t)
	files, err := Docs(root)
	if err != nil {
		t.Fatal(err)
	}
	checked, skipped := 0, 0
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range Extract(f, string(b)) {
			if s.Skip != "" {
				skipped++
				continue
			}
			checked++
			if errs := c.Check(s); len(errs) > 0 {
				t.Errorf("%s:%d: Go block doesn't type-check against the current API:\n\t%s",
					s.File, s.Line, strings.Join(errs, "\n\t"))
			}
		}
	}
	t.Logf("%d blocks checked, %d skipped, in %d files", checked, skipped, len(files))
}
