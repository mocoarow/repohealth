package testinv

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/source"
)

const (
	testPrefix  = "Test"
	buildPrefix = "//go:build "
)

// Func is the inventory of one function in a Go test file.
type Func struct {
	Dir         string   `json:"dir"`
	Pkg         string   `json:"pkg"`
	Name        string   `json:"name"`
	File        string   `json:"file"`
	Build       string   `json:"build"`
	Test        bool     `json:"test"`
	Checks      []Check  `json:"checks"`
	Skips       int      `json:"skips"`
	Cases       int      `json:"cases"`
	Runs        []string `json:"runs"`
	Expected    []string `json:"expected"`
	Fingerprint string   `json:"fingerprint"`
}

// Key identifies the function across revisions.
func (f Func) Key() string {
	return f.Dir + "/" + f.Pkg + "." + f.Name
}

// Go inventories the functions of the files source.GoTest accepts, ordered by file and line.
func Go(fsys fs.FS, cfg config.Config, files []string) ([]Func, error) {
	funcs := []Func{}

	for _, file := range slices.Sorted(slices.Values(files)) {
		if !source.GoTest(cfg, file) {
			continue
		}

		found, err := inventoryFile(fsys, file)
		if err != nil {
			return nil, err
		}

		funcs = append(funcs, found...)
	}

	return funcs, nil
}

func inventoryFile(fsys fs.FS, file string) ([]Func, error) {
	src, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}

	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", file, err)
	}

	funcs := []Func{}
	if ast.IsGenerated(f) {
		return funcs, nil
	}

	sc := newFileScope(f, fset, src)
	build := fileConstraint(file, buildConstraint(f))

	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}

		fp, err := fingerprint(fset, fn)
		if err != nil {
			return nil, fmt.Errorf("fingerprint %s: %w", file, err)
		}

		got := sc.collect(fn)
		rows := sc.tableRows(fn)
		funcs = append(funcs, Func{
			Dir:         path.Dir(file),
			Pkg:         f.Name.Name,
			Name:        source.GoFuncName(fn),
			File:        file,
			Build:       build,
			Test:        sc.isTestFunc(fn),
			Checks:      got.checks,
			Skips:       got.skips,
			Cases:       len(rows),
			Runs:        got.runs,
			Expected:    sc.wantFields(rows),
			Fingerprint: fp,
		})
	}

	return funcs, nil
}

func buildConstraint(f *ast.File) string {
	for _, group := range f.Comments {
		if group.Pos() >= f.Package {
			break
		}

		for _, c := range group.List {
			if expr, ok := strings.CutPrefix(c.Text, buildPrefix); ok {
				return strings.TrimSpace(expr)
			}
		}
	}

	return ""
}

func (sc fileScope) isTestFunc(fn *ast.FuncDecl) bool {
	if fn.Recv != nil || fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return false
	}

	param := fn.Type.Params.List[0]
	if len(param.Names) > 1 || !sc.isTestingTPtr(param.Type) {
		return false
	}

	rest, ok := strings.CutPrefix(fn.Name.Name, testPrefix)
	if !ok {
		return false
	}

	r, _ := utf8.DecodeRuneInString(rest)

	return rest == "" || !unicode.IsLower(r)
}
