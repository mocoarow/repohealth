package testinv

import (
	"go/ast"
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

type imports struct {
	testify map[string]bool
	testing string
}

func scanImports(f *ast.File) imports {
	imp := imports{testify: map[string]bool{}, testing: ""}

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
			imp.testify[name] = true
		case testingPath:
			imp.testing = name
		}
	}

	return imp
}

func (imp imports) testingTypeName(expr ast.Expr) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}

	pkg, ok := sel.X.(*ast.Ident)
	if !ok || imp.testing == "" || pkg.Name != imp.testing {
		return ""
	}

	return sel.Sel.Name
}

func (imp imports) isTestingT(expr ast.Expr) bool {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}

	return isTestingTypeName(imp.testingTypeName(expr))
}

func (imp imports) isTestingTPtr(expr ast.Expr) bool {
	star, ok := expr.(*ast.StarExpr)

	return ok && imp.testingTypeName(star.X) == "T"
}

func (imp imports) testingReceivers(fn *ast.FuncDecl) map[string]bool {
	names := map[string]bool{}

	ast.Inspect(fn, func(n ast.Node) bool {
		ft, ok := n.(*ast.FuncType)
		if !ok || ft.Params == nil {
			return true
		}

		for _, field := range ft.Params.List {
			if !imp.isTestingT(field.Type) {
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
}

func (imp imports) collect(fn *ast.FuncDecl) found {
	out := found{checks: []Check{}, skips: 0}
	receivers := imp.testingReceivers(fn)

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		out = imp.classify(out, sel, receivers)

		return true
	})

	return out
}

func (imp imports) classify(out found, sel *ast.SelectorExpr, receivers map[string]bool) found {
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
	case imp.testify[recv.Name]:
		out.checks = append(out.checks, Check{Kind: strings.TrimSuffix(name, formatSuffix), Expected: ""})
	case receivers[recv.Name] && isTFailMethod(name):
		out.checks = append(out.checks, Check{Kind: kindTFail, Expected: ""})
	case receivers[recv.Name] && isTSkipMethod(name):
		out.skips++
	}

	return out
}
