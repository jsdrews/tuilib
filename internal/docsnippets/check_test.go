package docsnippets

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

var (
	sharedOnce    sync.Once
	sharedChecker *Checker
	sharedErr     error
)

// checker shares one Checker across tests: loading the library from source
// is the slow part.
func checker(t *testing.T) *Checker {
	t.Helper()
	if testing.Short() {
		t.Skip("loads the library from source")
	}
	sharedOnce.Do(func() { sharedChecker, sharedErr = NewChecker(repoRoot(t)) })
	if sharedErr != nil {
		t.Fatal(sharedErr)
	}
	return sharedChecker
}

func fence(code string) string { return "```go\n" + code + "\n```\n" }

// TestCheck proves the check can fail: each bad block is a mistake a doc
// could make against the real API, and each good one is a shape the docs
// use that must not be flagged.
func TestCheck(t *testing.T) {
	c := checker(t)
	cases := []struct {
		name, md string
		want     string // substring of an error; "" means the block must pass
		line     int    // markdown line the error must be reported at, when set
	}{
		// Shapes the docs use, which must pass.
		{name: "settheme excerpt", md: fence("st := s.list.State()\nopts := t.List()\nopts.Title = \"Cities\"\ns.list = list.New(opts)\ns.list.Restore(st)")},
		{name: "method declarations", md: fence("func (s *Screen) SetTheme(t theme.Theme) {\n\tst := s.table.State()\n\ts.table = table.New(t.Table())\n\ts.table.Restore(st)\n}")},
		{name: "update cases reading m", md: fence("case table.QueryChangedMsg:\n    cmds = append(cmds, s.src.SetQuery(m.Raw, m.Terms, m.Sort, m.Desc))\ncase source.RequestMsg:\n    return s, nil")},
		{name: "cases closed by the excerpt's own brace", md: fence("case poll.RefreshMsg:\n    return s, nil\n}\ncmds = append(cmds, s.poll.Update(msg))")},
		{name: "a switch of its own", md: fence("switch {\ncase s.focus.Is(&s.list):\n}")},
		{name: "a statement then methods, no blank line", md: fence("s.tab = remote.NewTable(t.Table(), remote.Seekable[table.KeyedRow]{})\nfunc (s *Screen) Init() tea.Cmd { return s.tab.Init() }")},
		{name: "a type then the statements using it", md: fence("type row struct{ Name string }\n\nr := row{Name: \"a\"}\n_ = table.KeyedRow{Key: r.Name}")},
		{name: "the reader's own names", md: fence("if s.list.IsActivate(msg) {\n    return s, screen.Push(newDetail(s.fetch()))\n}")},
		{name: "an elided tail", md: fence("func (s *Screen) Update(msg tea.Msg) (screen.Screen, tea.Cmd) {\n    if s.confirmUp {\n        return s, nil\n    }\n    // … normal handling\n}")},
		{name: "a value on its own", md: fence("action.Action{Label: \"Sync\", Multi: true}")},
		{name: "a layout body", md: fence("return layout.HStack(\n    layout.Fixed(28, layout.Sized(&s.list)),\n    layout.Flex(1, layout.Sized(&s.detail)),\n)")},
		{name: "skip mark", md: "<!-- snippet: skip — pseudo-code -->\n" + fence("this is not Go at all")},
		{name: "context replaces a field's type", md: "<!-- snippet-context\ntype Screen struct {\n\tsnippetBase\n\tquery filter.Model\n}\n-->\n\n" + fence("s.query = filter.New(filter.Options{})\n_ = s.query.Focused()")},
		{name: "a whole program", md: fence("package main\n\nimport \"github.com/jsdrews/tuilib/pkg/theme\"\n\nfunc main() { _ = theme.Theme{} }")},

		// Mistakes, which must fail.
		{name: "method the type doesn't have", md: fence("st := s.list.Snapshot()\n_ = st"), want: "has no field or method Snapshot", line: 2},
		{name: "multi-value result as one argument", md: fence("return s, screen.Pop(s.list.Selected())"), want: "too many arguments in call to screen.Pop"},
		{name: "wrong component type", md: fence("s.table = list.New(t.List())"), want: "cannot use list.New"},
		{name: "function the package doesn't have", md: fence("s.list = list.NewList(t.List())"), want: "undefined: list.NewList"},
		{name: "options field that doesn't exist", md: fence("opts := t.List()\nopts.Titel = \"x\""), want: "has no field or method Titel", line: 3},
		{name: "message field that doesn't exist", md: fence("case table.QueryChangedMsg:\n    _ = m.Rawr"), want: "has no field or method Rawr", line: 3},
		{name: "wrong method signature in a declaration", md: fence("func (s *Screen) Init() tea.Cmd { return s.list.Init(1) }"), want: "too many arguments"},
		{name: "context field misused", md: "<!-- snippet-context\ntype Screen struct {\n\tsnippetBase\n\tquery filter.Model\n}\n-->\n\n" + fence("s.query = input.New(input.Options{})"), want: "cannot use input.New"},
		{name: "typo in a package name", md: fence("s.list = lisst.New(t.List())"), want: "undefined: lisst"},
		{name: "typo in a snippet-context", md: "<!-- snippet-context\ntype Screen struct {\n\tsnippetBase\n\tquery filtr.Model\n}\n-->\n\n" + fence("_ = s.query"), want: "undefined: filtr"},
		{name: "program missing an import", md: fence("package main\n\nfunc main() { _ = theme.Theme{} }"), want: "undefined: theme"},
		{name: "program with an unused import", md: fence("package main\n\nimport \"github.com/jsdrews/tuilib/pkg/theme\"\n\nfunc main() {}"), want: "imported and not used"},
		{name: "program using a reader name", md: fence("package main\n\nfunc main() { newDetail() }"), want: "undefined: newDetail"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snips := Extract("doc.md", tc.md)
			if len(snips) != 1 {
				t.Fatalf("extracted %d blocks, want 1", len(snips))
			}
			s := snips[0]
			if s.Skip != "" {
				if tc.want != "" {
					t.Fatalf("skipped (%s), want error %q", s.Skip, tc.want)
				}
				return
			}
			errs := c.Check(s)
			joined := strings.Join(errs, "\n")
			switch {
			case tc.want == "" && len(errs) > 0:
				t.Fatalf("want no errors, got:\n%s", joined)
			case tc.want != "" && !strings.Contains(joined, tc.want):
				t.Fatalf("want an error containing %q, got:\n%s", tc.want, joined)
			case tc.line > 0:
				at := ""
				for _, e := range errs {
					if strings.Contains(e, tc.want) {
						at = e
					}
				}
				if want := "doc.md:" + strconv.Itoa(tc.line) + ":"; !strings.Contains(at, want) {
					t.Fatalf("error reported at %q, want it at %s", at, want)
				}
			}
		})
	}
}

func TestOneEdit(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"lisst", "list", true}, {"lsit", "list", true}, {"lust", "list", true}, {"lis", "list", true},
		{"list", "list", false}, {"lists", "table", false}, {"apps", "app", true}, {"listss", "list", false},
	} {
		if got := oneEdit(c.a, c.b); got != c.want {
			t.Errorf("oneEdit(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestExtract(t *testing.T) {
	md := "intro\n\n<!-- snippet: skip — why -->\n```go\nskipped\n```\n\n- list item\n\n    ```go\n    indented()\n    ```\n\n```go\n--8<-- \"examples/quickstart/main.go\"\n```\n"
	got := Extract("x.md", md)
	if len(got) != 3 {
		t.Fatalf("got %d blocks, want 3", len(got))
	}
	if got[0].Skip != "why" || got[0].Line != 5 {
		t.Errorf("skip mark: got skip=%q line=%d, want why/5", got[0].Skip, got[0].Line)
	}
	if got[1].Code != "indented()" || got[1].Skip != "" {
		t.Errorf("indented block: got %q skip=%q", got[1].Code, got[1].Skip)
	}
	if got[2].Skip == "" {
		t.Errorf("an include of a compiled file should be skipped")
	}
}
