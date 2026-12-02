package testinv

import (
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"
)

const (
	testifyAssertPath  = "github.com/stretchr/testify/assert"
	testifyRequirePath = "github.com/stretchr/testify/require"
	testingPath        = "testing"

	kindTFail = "t.Fail"

	formatSuffix = "f"
)

func isMockVerifyMethod(name string) bool {
	switch name {
	case "AssertExpectations", "AssertCalled", "AssertNotCalled", "AssertNumberOfCalls", "AssertExpectationsForObjects":
		return true
	default:
		return false
	}
}

func isTFailMethod(name string) bool {
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf":
		return true
	default:
		return false
	}
}

func isTSkipMethod(name string) bool {
	switch name {
	case "Skip", "Skipf", "SkipNow":
		return true
	default:
		return false
	}
}

func isTestingTypeName(name string) bool {
	return name == "T" || name == "TB"
}

// Check is one assertion in a test function.
type Check struct {
	Kind     string `json:"kind"`
	Expected string `json:"expected"`
}

type fileScope struct {
	testify  map[string]bool
	testing  string
	fset     *token.FileSet
	src      []byte
	bindings []binding
	structs  map[string]*ast.StructType
}

func newFileScope(f *ast.File, fset *token.FileSet, src []byte) fileScope {
	testify, testing := scanImports(f)

	return fileScope{
		testify:  testify,
		testing:  testing,
		fset:     fset,
		src:      src,
		bindings: packageBindings(f),
		structs:  structTypes(f),
	}
}

func scanImports(f *ast.File) (map[string]bool, string) {
	testify := map[string]bool{}
	testing := ""

	for _, spec := range f.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}

		name := path.Base(p)
		if spec.Name != nil {
			name = spec.Name.Name
		}

		switch p {
		case testifyAssertPath, testifyRequirePath:
			testify[name] = true
		case testingPath:
			testing = name
		}
	}

	return testify, testing
}

func (sc fileScope) testingTypeName(expr ast.Expr) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}

	pkg, ok := sel.X.(*ast.Ident)
	if !ok || sc.testing == "" || pkg.Name != sc.testing {
		return ""
	}

	return sel.Sel.Name
}

func (sc fileScope) isTestingT(expr ast.Expr) bool {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	return isTestingTypeName(sc.testingTypeName(expr))
}

func (sc fileScope) isTestingTPtr(expr ast.Expr) bool {
	star, ok := expr.(*ast.StarExpr)

	return ok && sc.testingTypeName(star.X) == "T"
}

func (sc fileScope) testingReceivers(fn *ast.FuncDecl) map[string]bool {
	names := map[string]bool{}

	ast.Inspect(fn, func(n ast.Node) bool {
		ft, ok := n.(*ast.FuncType)
		if !ok || ft.Params == nil {
			return true
		}

		for _, field := range ft.Params.List {
			if !sc.isTestingT(field.Type) {
				continue
			}

			for _, id := range field.Names {
				names[id.Name] = true
			}
		}

		return true
	})

	return names
}

type found struct {
	checks []Check
	skips  int
	runs   []string
}

func (sc fileScope) collect(fn *ast.FuncDecl) found {
	out := found{checks: []Check{}, skips: 0, runs: []string{}}
	receivers := sc.testingReceivers(fn)

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		out = sc.classify(out, call, sel, receivers)

		return true
	})

	return out
}

func runName(call *ast.CallExpr) (string, bool) {
	if len(call.Args) == 0 {
		return "", false
	}

	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}

	name, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}

	return name, true
}

func (sc fileScope) classify(out found, call *ast.CallExpr, sel *ast.SelectorExpr, receivers map[string]bool) found {
	name := sel.Sel.Name

	if isMockVerifyMethod(name) {
		out.checks = append(out.checks, Check{Kind: name, Expected: ""})

		return out
	}

	recv, ok := sel.X.(*ast.Ident)
	if !ok {
		return out
	}

	switch {
	case sc.testify[recv.Name]:
		kind := strings.TrimSuffix(name, formatSuffix)
		out.checks = append(out.checks, Check{Kind: kind, Expected: sc.expectedArg(kind, call)})
	case receivers[recv.Name] && name == "Run":
		if run, ok := runName(call); ok {
			out.runs = append(out.runs, run)
		}
	case receivers[recv.Name] && isTFailMethod(name):
		out.checks = append(out.checks, Check{Kind: kindTFail, Expected: ""})
	case receivers[recv.Name] && isTSkipMethod(name):
		out.skips++
	}

	return out
}
