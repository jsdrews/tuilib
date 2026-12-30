// Package docsnippets type-checks the Go code blocks in tuilib's docs
// against the real API, so a snippet an agent or a reader copies can't
// silently drift from the code. The blocks are also what kb/ carries.
//
// Most blocks are excerpts, not programs: the lines of a SetTheme or an
// Update case, using s.list or msg without declaring them. Each block is
// checked inside a shared skeleton (testdata/skeleton.go): a Screen with the
// fields the docs use, t and msg in scope, and stubs for the helpers they
// call. A block is split into its declarations, which go at the top level,
// and its statements, which become a method body; a body that starts with
// `case` sits inside a type switch on msg.
//
// A block opts out with a comment on the line before its fence:
//
//	<!-- snippet: skip — why -->
//
// and a file adds declarations for the blocks after it with
//
//	<!-- snippet-context
//	type Screen struct { base; tab *remote.Table }
//	-->
//
// A declaration in a block or a context replaces the skeleton's one of the
// same name. Only hard type errors fail; unused variables and imports don't.
package docsnippets

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// Snippet is one fenced Go block.
type Snippet struct {
	File    string // repo-relative
	Line    int    // 1-based line of the first code line
	Code    string
	Skip    string // reason, when marked skip
	Context string // declarations from snippet-context comments above it
}

var (
	fenceOpen   = regexp.MustCompile("^(\\s*)```go\\s*$")
	fenceClose  = regexp.MustCompile("^\\s*```\\s*$")
	skipMark    = regexp.MustCompile(`^\s*<!--\s*snippet:\s*skip\b\s*(.*?)\s*-->\s*$`)
	contextOpen = regexp.MustCompile(`^\s*<!--\s*snippet-context\s*$`)
	includeLine = regexp.MustCompile(`^\s*--8<--`)
)

// Extract returns the Go blocks in a markdown file, with the skip marks and
// context that apply to each.
func Extract(file, text string) []Snippet {
	lines := strings.Split(text, "\n")
	var out []Snippet
	var context strings.Builder
	for i := 0; i < len(lines); i++ {
		if contextOpen.MatchString(lines[i]) {
			for i++; i < len(lines) && !strings.Contains(lines[i], "-->"); i++ {
				context.WriteString(lines[i] + "\n")
			}
			continue
		}
		m := fenceOpen.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		indent := len(m[1])
		s := Snippet{File: file, Line: i + 2, Context: context.String()}
		for j := i - 1; j >= 0; j-- {
			if strings.TrimSpace(lines[j]) == "" {
				continue
			}
			if sm := skipMark.FindStringSubmatch(lines[j]); sm != nil {
				s.Skip = strings.TrimLeft(sm[1], "—-: ")
				if s.Skip == "" {
					s.Skip = "marked skip"
				}
			}
			break
		}
		var body []string
		for i++; i < len(lines) && !fenceClose.MatchString(lines[i]); i++ {
			l := lines[i]
			if len(l) >= indent && strings.TrimSpace(l[:indent]) == "" {
				l = l[indent:]
			}
			body = append(body, l)
		}
		s.Code = strings.Join(body, "\n")
		if len(body) == 1 && includeLine.MatchString(body[0]) {
			s.Skip = "included from a compiled file"
		}
		out = append(out, s)
	}
	return out
}

// segment is a run of lines [from, to) that is either top-level
// declarations or statements.
type segment struct {
	from, to int
	decl     bool
}

var declStart = regexp.MustCompile(`^(func|type|var|const|import)\b`)

// segments splits code into declarations and statements. A declaration
// starts at a column-0 func/type/var/const/import and ends where its brackets
// close; everything else is a statement. A block that sets a field and then
// defines methods with no blank line between gets both placed correctly.
func segments(code string) []segment {
	lines := strings.Split(code, "\n")
	var out []segment
	add := func(from, to int, decl bool) {
		if to <= from {
			return
		}
		if decl && !parsesAsDecls(strings.Join(lines[from:to], "\n")) {
			decl = false
		}
		if n := len(out); n > 0 && out[n-1].decl == decl && out[n-1].to == from {
			out[n-1].to = to
			return
		}
		out = append(out, segment{from, to, decl})
	}
	stmt := 0
	for i := 0; i < len(lines); i++ {
		if !declStart.MatchString(lines[i]) {
			continue
		}
		add(stmt, i, false)
		j, depth := i, 0
		for ; j < len(lines); j++ {
			depth += bracketDelta(lines[j])
			if depth <= 0 {
				break
			}
		}
		add(i, j+1, true)
		i, stmt = j, j+1
	}
	add(stmt, len(lines), false)
	return out
}

var (
	caseLine  = regexp.MustCompile(`^(case |default:)`)
	usesM     = regexp.MustCompile(`\bm\.`)
	declaresM = regexp.MustCompile(`\bm :=`)
)

// line is a line of generated source; src is its index in the snippet, or
// -1 for a line the wrapper added.
type line struct {
	text string
	src  int
}

// switchCases puts column-0 case lines, and what they hold, inside a type
// switch on msg, binding m when the cases read m.
func switchCases(lines []line) []line {
	var out, cases []line
	// closer is the excerpt's own closing brace, when it shows the end of
	// the switch its cases came from.
	flush := func(closer *line) {
		if cases == nil {
			return
		}
		v := "msg"
		var b strings.Builder
		for _, l := range cases {
			b.WriteString(l.text + "\n")
		}
		if usesM.MatchString(b.String()) && !declaresM.MatchString(b.String()) {
			v = "m"
		}
		out = append(out, line{fmt.Sprintf("switch %s := msg.(type) {", v), -1})
		out = append(out, cases...)
		if closer == nil {
			closer = &line{"}", -1}
		}
		out = append(out, *closer, line{"_ = " + v, -1})
		cases = nil
	}
	depth := 0 // within the excerpt's own brackets, whose case lines are its own
	for _, l := range lines {
		indented := l.text == "" || strings.HasPrefix(l.text, " ") || strings.HasPrefix(l.text, "\t") || strings.HasPrefix(l.text, "//")
		d := depth
		depth += bracketDelta(l.text)
		switch {
		case d > 0:
			if cases != nil {
				cases = append(cases, l)
			} else {
				out = append(out, l)
			}
		case caseLine.MatchString(l.text):
			cases = append(cases, l)
		case cases != nil && indented:
			cases = append(cases, l)
		case cases != nil && l.text == "}":
			flush(&l)
		default:
			flush(nil)
			out = append(out, l)
		}
	}
	flush(nil)
	return out
}

// emit writes lines, with a //line directive wherever the next original line
// doesn't follow the previous one, so errors point at the markdown.
func emit(b *strings.Builder, file string, first int, lines []line) {
	next := -2
	for _, l := range lines {
		if l.src >= 0 && l.src != next {
			fmt.Fprintf(b, "//line %s:%d\n", file, first+l.src)
		}
		b.WriteString(l.text + "\n")
		next = -2
		if l.src >= 0 {
			next = l.src + 1
		}
	}
}

func bracketDelta(l string) int {
	d, quote := 0, rune(0)
	for i, r := range l {
		switch {
		case quote != 0:
			if r == quote && (i == 0 || l[i-1] != '\\') {
				quote = 0
			}
		case r == '"' || r == '`' || r == '\'':
			quote = r
		case r == '/' && strings.HasPrefix(l[i:], "//"):
			return d
		case strings.ContainsRune("({[", r):
			d++
		case strings.ContainsRune(")}]", r):
			d--
		}
	}
	return d
}

func parsesAsDecls(code string) bool {
	_, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+code, parser.SkipObjectResolution)
	return err == nil
}

var hasPackage = regexp.MustCompile(`(?m)^package \w+`)

// candidates are the result types a statement body is tried against: what it
// returns depends on which method the excerpt came from.
var candidates = []string{"", "(screen.Screen, tea.Cmd)", "tea.Cmd", "layout.Node", "[]help.Section",
	"[]key.Binding", "action.Set", "string", "bool", "error"}

// Source builds the Go file a snippet is checked as, given the skeleton.
// result is the body's result type.
func (s Snippet) Source(skeleton, result string) (string, error) {
	if hasPackage.MatchString(s.Code) {
		code := hasPackage.ReplaceAllString(s.Code, "package snip")
		return fmt.Sprintf("//line %s:%d\n%s\n", s.File, s.Line, code), nil
	}
	lines := strings.Split(s.Code, "\n")
	var decls, body strings.Builder
	for _, sg := range segments(s.Code) {
		var part []line
		for i := sg.from; i < sg.to; i++ {
			part = append(part, line{lines[i], i})
		}
		if sg.decl {
			emit(&decls, s.File, s.Line, part)
		} else {
			emit(&body, s.File, s.Line, switchCases(part))
		}
	}
	own := decls.String() + s.Context
	file := mergeSkeleton(skeleton, own) + "\n" + s.Context + "\n" + decls.String()
	if b := body.String(); strings.TrimSpace(b) != "" {
		// The body gets a block of its own so it may redeclare t or cmd.
		file += fmt.Sprintf("\nfunc (s *Screen) snippet(msg tea.Msg) %s {\n\tvar t, th theme.Theme\n\tvar cmd tea.Cmd\n\tvar cmds []tea.Cmd\n\t_, _, _, _ = t, th, cmd, cmds\n\t{\n%s\t}\n\tpanic(0)\n}\n", result, b)
	}
	return file, nil
}

// mergeSkeleton drops every skeleton declaration that own redeclares, and
// every import whose name own declares at the top level.
func mergeSkeleton(skeleton, own string) string {
	fset := token.NewFileSet()
	sk, err := parser.ParseFile(fset, "skeleton.go", skeleton, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		panic(err)
	}
	names := map[string]bool{}
	if f, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+own, parser.SkipObjectResolution); err == nil {
		for _, d := range f.Decls {
			for _, n := range declNames(d) {
				names[n] = true
			}
		}
	}
	var b strings.Builder
	b.WriteString("package snip\n\n")
	for _, d := range sk.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			b.WriteString("import (\n")
			for _, sp := range g.Specs {
				is := sp.(*ast.ImportSpec)
				if !names[importName(is)] {
					fmt.Fprintf(&b, "\t%s\n", src(fset, skeleton, is))
				}
			}
			b.WriteString(")\n")
			continue
		}
		drop := false
		for _, n := range declNames(d) {
			if names[n] {
				drop = true
			}
		}
		if names["Screen"] && isScreenDecl(d) {
			drop = true
		}
		if !drop {
			b.WriteString(src(fset, skeleton, d) + "\n")
		}
	}
	return b.String()
}

func isScreenDecl(d ast.Decl) bool {
	if f, ok := d.(*ast.FuncDecl); ok && f.Recv != nil {
		return recvName(f) == "Screen"
	}
	return false
}

func declNames(d ast.Decl) []string {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Recv != nil {
			return []string{recvName(d) + "." + d.Name.Name}
		}
		return []string{d.Name.Name}
	case *ast.GenDecl:
		var out []string
		for _, sp := range d.Specs {
			switch sp := sp.(type) {
			case *ast.TypeSpec:
				out = append(out, sp.Name.Name)
			case *ast.ValueSpec:
				for _, n := range sp.Names {
					out = append(out, n.Name)
				}
			}
		}
		return out
	}
	return nil
}

func recvName(f *ast.FuncDecl) string {
	t := f.Recv.List[0].Type
	if st, ok := t.(*ast.StarExpr); ok {
		t = st.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func importName(is *ast.ImportSpec) string {
	if is.Name != nil {
		return is.Name.Name
	}
	p := strings.Trim(is.Path.Value, `"`)
	return p[strings.LastIndex(p, "/")+1:]
}

func src(fset *token.FileSet, text string, n ast.Node) string {
	return text[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset]
}

// Checker type-checks snippets with one importer, so the library is loaded
// from source once per run, not once per snippet.
type Checker struct {
	Skeleton string
	pkgOnce  sync.Once
	pkgNames map[string]bool
	once     sync.Once
	imp      *importerAt
	dir      string
}

func NewChecker(root string) (*Checker, error) {
	sk, err := os.ReadFile(filepath.Join(root, "internal/docsnippets/testdata/skeleton.go"))
	if err != nil {
		return nil, err
	}
	return &Checker{Skeleton: string(sk), dir: root}, nil
}

// Check returns the hard type errors in s, positioned at its markdown lines.
// A parse error is returned the same way.
func (c *Checker) Check(s Snippet) []string {
	c.once.Do(func() {
		c.imp = &importerAt{
			imp:   importer.ForCompiler(token.NewFileSet(), "source", nil).(types.ImporterFrom),
			dir:   c.dir,
			cache: map[string]*types.Package{},
		}
	})
	var best []string
	for _, result := range candidates {
		errs := c.check(s, result)
		if len(errs) == 0 {
			return nil
		}
		if best == nil || len(errs) < len(best) {
			best = errs
		}
		if hasPackage.MatchString(s.Code) {
			break
		}
	}
	return best
}

func (c *Checker) check(s Snippet, result string) []string {
	code, err := s.Source(c.Skeleton, result)
	if err != nil {
		return []string{err.Error()}
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(c.dir, "snippet.go"), code, parser.ParseComments)
	if err != nil {
		return strings.Split(err.Error(), "\n")
	}
	var errs []string
	conf := types.Config{
		Importer: c.imp,
		Error: func(err error) {
			te, ok := err.(types.Error)
			if !ok {
				return
			}
			// A whole program must build as written; an excerpt is held to
			// the API only (see readerSupplied). Errors in the skeleton or a
			// snippet-context, which have no //line into the markdown, are
			// never excused: a broken skeleton would silence every check.
			if !hasPackage.MatchString(s.Code) {
				inDoc := te.Fset.Position(te.Pos).Filename == filepath.Join(c.dir, s.File)
				if te.Soft || (inDoc && readerSupplied.MatchString(te.Msg) && !packageTypo(te.Msg, c.packages())) {
					return
				}
			}
			errs = append(errs, te.Error())
		},
	}
	conf.Check("snip", fset, []*ast.File{f}, nil)
	return errs
}

// readerSupplied matches errors about names an excerpt leaves to the reader's
// app: a bare identifier nobody declared (newDetail, fetchedMsg) or a field of
// the screen the skeleton doesn't have (s.fetch). go/types reports nothing
// further about an expression once one of its names is undefined, so this
// trusts the reader's names without excusing any use of tuilib's. A whole file
// (a block with a package clause) gets no such trust.
//
// A reader's variable that shares a package's name (key, from `for _, key :=`
// just above the excerpt) reads as that package used as a value; it is the
// same undefined name.
//
// An excerpt may also stop before its function does (`// … normal handling`)
// or show a value on its own, so neither a missing return nor an unused
// expression fails it.
var readerSupplied = regexp.MustCompile(`^undefined: \w+$|^[\w.]+ undefined \(type \*Screen has no field or method \w+\)$|^use of package \w+ not in selector$|^missing return$| is not used$`)

// packages returns the names the skeleton imports.
func (c *Checker) packages() map[string]bool {
	c.pkgOnce.Do(func() {
		c.pkgNames = map[string]bool{}
		f, err := parser.ParseFile(token.NewFileSet(), "", c.Skeleton, parser.ImportsOnly)
		if err != nil {
			panic(err)
		}
		for _, is := range f.Imports {
			c.pkgNames[importName(is)] = true
		}
	})
	return c.pkgNames
}

var undefinedName = regexp.MustCompile(`^undefined: (\w+)$`)

// packageTypo reports an undefined name one edit from an imported package's
// (lisst.New): a typo, not a name the reader supplies.
func packageTypo(msg string, pkgs map[string]bool) bool {
	m := undefinedName.FindStringSubmatch(msg)
	if m == nil || len(m[1]) < 4 {
		return false
	}
	for p := range pkgs {
		if len(p) >= 4 && oneEdit(m[1], p) {
			return true
		}
	}
	return false
}

// oneEdit reports whether a and b differ by one insertion, deletion,
// substitution or adjacent swap.
func oneEdit(a, b string) bool {
	if a == b {
		return false
	}
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) == len(b) {
		if a[i+1:] == b[i+1:] {
			return true
		}
		return i+1 < len(a) && a[i] == b[i+1] && a[i+1] == b[i] && a[i+2:] == b[i+2:]
	}
	return a[i:] == b[i+1:]
}

// importerAt resolves imports from the repo root, so module paths resolve
// through go.mod, and caches by path: the source importer runs `go list` on
// every call, even for a package it has already loaded.
type importerAt struct {
	imp   types.ImporterFrom
	dir   string
	cache map[string]*types.Package
}

func (i *importerAt) Import(path string) (*types.Package, error) { return i.ImportFrom(path, i.dir, 0) }
func (i *importerAt) ImportFrom(path, _ string, mode types.ImportMode) (*types.Package, error) {
	if p, ok := i.cache[path]; ok {
		return p, nil
	}
	p, err := i.imp.ImportFrom(path, i.dir, mode)
	if err == nil {
		i.cache[path] = p
	}
	return p, err
}
