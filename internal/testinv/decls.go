package testinv

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"

	"github.com/mocoarow/repohealth/internal/source"
)

// ErrUnparsable is the error Decls returns when a Go file does not parse.
var ErrUnparsable = errors.New("go file does not parse")

// UnparsableError names the Go file that Decls could not parse.
type UnparsableError struct {
	File string
	Err  error
}

func (e *UnparsableError) Error() string {
	return "parse " + e.File + ": " + e.Err.Error()
}

func (e *UnparsableError) Unwrap() []error {
	return []error{ErrUnparsable, e.Err}
}

// Decl is a function, method or type that a non-test Go file declares.
type Decl struct {
	Dir  string `json:"dir"`
	Name string `json:"name"`
}

// Decls lists the declarations of the non-test Go files that the go command reads.
func Decls(fsys fs.FS, files []string) ([]Decl, error) {
	decls := []Decl{}

	for _, file := range slices.Sorted(slices.Values(files)) {
		if !source.IsGoProduction(file) {
			continue
		}

		found, err := fileDecls(fsys, file)
		if err != nil {
			return nil, err
		}

		decls = append(decls, found...)
	}

	return decls, nil
}

func fileDecls(fsys fs.FS, file string) ([]Decl, error) {
	src, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}

	f, err := parser.ParseFile(token.NewFileSet(), file, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, &UnparsableError{File: file, Err: err}
	}

	dir := path.Dir(file)
	decls := []Decl{}

	for _, decl := range f.Decls {
		for _, name := range declNames(decl) {
			decls = append(decls, Decl{Dir: dir, Name: name})
		}
	}

	return decls, nil
}

func declNames(decl ast.Decl) []string {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return []string{source.GoDeclName(d)}
	case *ast.GenDecl:
		names := []string{}

		for _, spec := range d.Specs {
			if ts, ok := spec.(*ast.TypeSpec); ok {
				names = append(names, ts.Name.Name)
			}
		}

		return names
	default:
		return nil
	}
}
