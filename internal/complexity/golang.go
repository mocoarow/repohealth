package complexity

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"slices"

	"github.com/fzipp/gocyclo"
	"github.com/uudashr/gocognit"

	"github.com/mocoarow/repohealth/internal/config"
	"github.com/mocoarow/repohealth/internal/source"
)

// CycloNotMeasured is the Cyclo of a function in a language without a cyclomatic measure.
const CycloNotMeasured = 0

// Function is the complexity of one function.
type Function struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Name   string `json:"name"`
	Cyclo  int    `json:"cyclo"`
	Cognit int    `json:"cognit"`
}

// Go measures the hand-written functions in the files source.GoProduction accepts.
func Go(fsys fs.FS, cfg config.Config, files []string) ([]Function, error) {
	funcs := []Function{}

	for _, file := range files {
		if !source.GoProduction(cfg, file) {
			continue
		}

		found, err := measureFile(fsys, file)
		if err != nil {
			return nil, err
		}

		funcs = append(funcs, found...)
	}

	slices.SortFunc(funcs, func(a, b Function) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})

	return funcs, nil
}

func measureFile(fsys fs.FS, file string) ([]Function, error) {
	src, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}

	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, file, src, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", file, err)
	}

	funcs := []Function{}
	if ast.IsGenerated(f) {
		return funcs, nil
	}

	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}

		funcs = append(funcs, Function{
			File:   file,
			Line:   fset.Position(fn.Pos()).Line,
			Name:   source.GoFuncName(fn),
			Cyclo:  gocyclo.Complexity(fn),
			Cognit: gocognit.Complexity(fn),
		})
	}

	return funcs, nil
}
