package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const mainPath = "cmd/aoc/main.go"

type args struct {
	day  int
	part int
}

// file is a pending write: nothing touches disk until every file has been
// generated successfully, so a failed run leaves the repo unchanged.
type file struct {
	path    string
	content []byte
}

// edit inserts text at a byte offset of the original source.
type edit struct {
	offset int
	text   string
}

func main() {
	var args args
	flag.IntVar(&args.day, "day", -1, "day to add")
	flag.IntVar(&args.part, "part", -1, "part to add")

	flag.Parse()

	if args.day < 1 || args.day > 99 || args.part < 1 {
		log.Fatalf("Day (%d) or part (%d) unspecified or invalid", args.day, args.part)
	}

	if err := run(args); err != nil {
		log.Fatal(err)
	}
}

func run(args args) error {
	module, err := modulePath()
	if err != nil {
		return err
	}

	pkg := fmt.Sprintf("day%02d", args.day)
	dir := filepath.Join("internal", pkg)
	solutionPath := filepath.Join(dir, pkg+".go")
	testPath := filepath.Join(dir, pkg+"_test.go")

	var files []file
	if args.part == 1 {
		// The directory may already exist (e.g. from `aoc -fetch` or sample
		// inputs), so only refuse if the Go files themselves are present.
		for _, path := range []string{solutionPath, testPath} {
			if _, err := os.Stat(path); err == nil {
				return fmt.Errorf("%s already exists", path)
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		solution, err := format.Source([]byte(newSolutionFile(pkg)))
		if err != nil {
			return err
		}
		test, err := format.Source([]byte(newTestFile(pkg, module)))
		if err != nil {
			return err
		}
		files = append(files, file{solutionPath, solution}, file{testPath, test})
	} else {
		solution, err := addPartToSolution(solutionPath, args.part)
		if err != nil {
			return err
		}
		test, err := addPartToTest(testPath, args.part)
		if err != nil {
			return err
		}
		files = append(files, file{solutionPath, solution}, file{testPath, test})
	}

	main, err := addPartToMain(mainPath, module, pkg, args.day, args.part)
	if err != nil {
		return err
	}
	files = append(files, file{mainPath, main})

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range files {
		if err := os.WriteFile(f.path, f.content, 0o644); err != nil {
			return err
		}
		log.Println(f.path)
	}
	return nil
}

// modulePath reads the module path from go.mod in the current directory,
// which also checks that the command is being run from the repo root.
func modulePath() (string, error) {
	f, err := os.Open("go.mod")
	if err != nil {
		return "", fmt.Errorf("must be run from the repository root: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", errors.New("no module directive in go.mod")
}

func newSolutionFile(pkg string) string {
	return fmt.Sprintf(`package %s

import (
	"errors"
	"io"
)
%s`, pkg, partStub(1))
}

func newTestFile(pkg, module string) string {
	return fmt.Sprintf(`package %s

import (
	"testing"

	%q
)

func TestSamples(t *testing.T) { aoctest.Run(t, Part1) }
`, pkg, module+"/internal/aoctest")
}

func partStub(part int) string {
	return fmt.Sprintf(`
func Part%d(input io.Reader) (string, error) {
	return "", errors.New("Not implemented yet")
}
`, part)
}

func partName(part int) string {
	return fmt.Sprintf("Part%d", part)
}

// addPartToSolution appends a PartN stub to an existing day's solution file,
// adding the imports the stub needs.
func addPartToSolution(path string, part int) ([]byte, error) {
	src, fset, f, err := parseFile(path)
	if err != nil {
		return nil, err
	}

	funcs := map[string]bool{}
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
			funcs[fn.Name.Name] = true
		}
	}
	if !funcs[partName(part-1)] {
		return nil, fmt.Errorf("%s: %s not found; add part %d first", path, partName(part-1), part-1)
	}
	if funcs[partName(part)] {
		return nil, fmt.Errorf("%s: %s already exists", path, partName(part))
	}

	edits := []edit{{len(src), partStub(part)}}
	for _, imp := range []string{"errors", "io"} {
		if e, ok := ensureImport(fset, f, imp, false); ok {
			edits = append(edits, e)
		}
	}
	return applyEdits(path, src, edits)
}

// addPartToTest adds PartN to the aoctest.Run call in a day's test file.
func addPartToTest(path string, part int) ([]byte, error) {
	src, fset, f, err := parseFile(path)
	if err != nil {
		return nil, err
	}

	var call *ast.CallExpr
	ast.Inspect(f, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Run" {
			return true
		}
		if x, ok := sel.X.(*ast.Ident); ok && x.Name == "aoctest" {
			call = c
			return false
		}
		return true
	})
	if call == nil {
		return nil, fmt.Errorf("%s: no aoctest.Run call found", path)
	}

	// Arguments are t followed by Part1..Part(N-1), in order.
	if len(call.Args) != part {
		return nil, fmt.Errorf("%s: aoctest.Run has %d part(s), expected %d", path, len(call.Args)-1, part-1)
	}
	last := call.Args[len(call.Args)-1]
	if id, ok := last.(*ast.Ident); !ok || id.Name != partName(part-1) {
		return nil, fmt.Errorf("%s: last argument to aoctest.Run is not %s", path, partName(part-1))
	}

	return applyEdits(path, src, []edit{{offset(fset, last.End()), ", " + partName(part)}})
}

// addPartToMain registers the day/part in the solver map of cmd/aoc, adding
// the day's import when the day is new.
func addPartToMain(path, module, pkg string, day, part int) ([]byte, error) {
	src, fset, f, err := parseFile(path)
	if err != nil {
		return nil, err
	}

	days, err := findDaysMap(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	solver := fmt.Sprintf("%s.%s", pkg, partName(part))
	var edits []edit

	entry, after, err := findIntKey(days, day)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	if part == 1 {
		if entry != nil {
			return nil, fmt.Errorf("%s: day %d is already registered", path, day)
		}
		line := fmt.Sprintf("%d: {1: %s},", day, solver)
		if after != nil {
			// Keep the map sorted: insert before the first larger day.
			edits = append(edits, edit{offset(fset, after.Pos()), line + "\n\t"})
		} else {
			edits = append(edits, edit{offset(fset, days.Rbrace), "\t" + line + "\n"})
			if len(days.Elts) == 0 {
				edits[0].text = "\n" + edits[0].text
			}
		}
		if e, ok := ensureImport(fset, f, module+"/internal/"+pkg, true); ok {
			edits = append(edits, e)
		}
	} else {
		if entry == nil {
			return nil, fmt.Errorf("%s: day %d is not registered; add part 1 first", path, day)
		}
		parts, ok := entry.Value.(*ast.CompositeLit)
		if !ok {
			return nil, fmt.Errorf("%s: day %d entry is not a composite literal", path, day)
		}
		prev, _, err := findIntKey(parts, part-1)
		if err != nil {
			return nil, fmt.Errorf("%s: day %d: %w", path, day, err)
		}
		if prev == nil {
			return nil, fmt.Errorf("%s: day %d part %d is not registered", path, day, part-1)
		}
		if cur, _, _ := findIntKey(parts, part); cur != nil {
			return nil, fmt.Errorf("%s: day %d part %d is already registered", path, day, part)
		}
		last := parts.Elts[len(parts.Elts)-1]
		edits = append(edits, edit{offset(fset, last.End()), fmt.Sprintf(", %d: %s", part, solver)})
	}

	return applyEdits(path, src, edits)
}

// findDaysMap returns the composite literal assigned to the package-level
// `days` variable.
func findDaysMap(f *ast.File) (*ast.CompositeLit, error) {
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			vs := spec.(*ast.ValueSpec)
			for i, name := range vs.Names {
				if name.Name != "days" || i >= len(vs.Values) {
					continue
				}
				if lit, ok := vs.Values[i].(*ast.CompositeLit); ok {
					return lit, nil
				}
			}
		}
	}
	return nil, errors.New("var days = map[...]{...} not found")
}

// findIntKey looks up an integer-keyed element of a map literal. It returns
// the matching element, if any, and the first element with a larger key, if
// any.
func findIntKey(lit *ast.CompositeLit, key int) (match, after *ast.KeyValueExpr, err error) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return nil, nil, errors.New("map literal element is not key: value")
		}
		bl, ok := kv.Key.(*ast.BasicLit)
		if !ok || bl.Kind != token.INT {
			return nil, nil, fmt.Errorf("map key %T is not an integer literal", kv.Key)
		}
		k, err := strconv.Atoi(bl.Value)
		if err != nil {
			return nil, nil, err
		}
		switch {
		case k == key:
			match = kv
		case k > key && after == nil:
			after = kv
		}
	}
	return match, after, nil
}

// ensureImport returns an edit adding importPath to f, or false if it is
// already imported. With last set, the import goes after the final existing
// one (the module's own group); otherwise it goes first (the standard library
// group). Either way gofmt sorts it within its group.
func ensureImport(fset *token.FileSet, f *ast.File, importPath string, last bool) (edit, bool) {
	for _, imp := range f.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == importPath {
			return edit{}, false
		}
	}

	quoted := strconv.Quote(importPath)
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT || !gen.Lparen.IsValid() {
			continue
		}
		if last && len(gen.Specs) > 0 {
			return edit{offset(fset, gen.Specs[len(gen.Specs)-1].End()), "\n\t" + quoted}, true
		}
		return edit{offset(fset, gen.Lparen) + 1, "\n\t" + quoted}, true
	}

	// No parenthesized import block: add a standalone import after the
	// package clause.
	return edit{offset(fset, f.Name.End()), "\n\nimport " + quoted}, true
}

func parseFile(path string) ([]byte, *token.FileSet, *ast.File, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, nil, err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, nil, nil, err
	}
	return src, fset, f, nil
}

func offset(fset *token.FileSet, pos token.Pos) int {
	return fset.Position(pos).Offset
}

// applyEdits applies the insertions to src and gofmts the result, which also
// sorts any added imports into place.
func applyEdits(path string, src []byte, edits []edit) ([]byte, error) {
	slices.SortStableFunc(edits, func(a, b edit) int { return b.offset - a.offset })
	out := slices.Clone(src)
	for _, e := range edits {
		out = slices.Insert(out, e.offset, []byte(e.text)...)
	}
	formatted, err := format.Source(out)
	if err != nil {
		return nil, fmt.Errorf("%s: formatting generated code: %w", path, err)
	}
	return formatted, nil
}
