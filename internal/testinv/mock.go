package testinv

import (
	"go/ast"
	"go/token"
	"strings"
)

const (
	kindExpect      = "EXPECT"
	kindExpectValue = "EXPECT.value"
	kindExpectAny   = "EXPECT.any"
	kindTimes       = "Times"
	kindMaybe       = "Maybe"
	kindNewMock     = "NewMock"
	kindBareMock    = "BareMock"

	expecterName   = "EXPECT"
	onName         = "On"
	newName        = "new"
	maybeName      = "Maybe"
	timesName      = "Times"
	onceName       = "Once"
	twiceName      = "Twice"
	anythingName   = "Anything"
	anythingOfType = "AnythingOfType"
)

func isMockTypeName(name string) bool {
	return strings.HasPrefix(name, "Mock") || strings.HasPrefix(name, "mock")
}

func isMockConstructor(name string) bool {
	return strings.HasPrefix(name, "NewMock") || strings.HasPrefix(name, "newMock")
}

func isCountMethod(name string, args int) bool {
	switch name {
	case onceName, twiceName:
		return args == 0
	case timesName:
		return args == 1
	default:
		return false
	}
}

func passesT(call *ast.CallExpr, receivers map[string]bool) bool {
	for _, arg := range call.Args {
		if id, ok := arg.(*ast.Ident); ok && receivers[id.Name] {
			return true
		}
	}

	return false
}

func (sc fileScope) isAnyMatcher(expr ast.Expr) bool {
	if call, ok := expr.(*ast.CallExpr); ok {
		expr = call.Fun
	}

	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	pkg, isIdent := sel.X.(*ast.Ident)
	if !isIdent || sc.mock == "" || pkg.Name != sc.mock {
		return false
	}

	return sel.Sel.Name == anythingName || sel.Sel.Name == anythingOfType
}

func (sc fileScope) argChecks(args []ast.Expr) []Check {
	checks := make([]Check, 0, 1+len(args))
	checks = append(checks, Check{Kind: kindExpect, Expected: ""})

	for _, arg := range args {
		kind := kindExpectValue
		if sc.isAnyMatcher(arg) {
			kind = kindExpectAny
		}

		checks = append(checks, Check{Kind: kind, Expected: ""})
	}

	return checks
}

func isExpecterCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)

	return ok && sel.Sel.Name == expecterName
}

func isStringLit(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)

	return ok && lit.Kind == token.STRING
}

func (sc fileScope) selectorMockChecks(call *ast.CallExpr, sel *ast.SelectorExpr, receivers map[string]bool) []Check {
	name := sel.Sel.Name

	switch {
	case isExpecterCall(sel.X):
		return sc.argChecks(call.Args)
	case isMockConstructor(name):
		if passesT(call, receivers) {
			return []Check{{Kind: kindNewMock, Expected: ""}}
		}
	case isCountMethod(name, len(call.Args)):
		return []Check{{Kind: kindTimes, Expected: ""}}
	case name == maybeName && len(call.Args) == 0:
		return []Check{{Kind: kindMaybe, Expected: ""}}
	case name == onName && len(call.Args) > 0 && isStringLit(call.Args[0]):
		return sc.argChecks(call.Args[1:])
	}

	return nil
}

func unwrapIndex(expr ast.Expr) ast.Expr {
	switch x := expr.(type) {
	case *ast.IndexExpr:
		return x.X
	case *ast.IndexListExpr:
		return x.X
	default:
		return expr
	}
}

func baseName(expr ast.Expr) string {
	switch x := unwrapIndex(expr).(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	default:
		return ""
	}
}

// mockCallChecks reports the mockery and testify/mock setup performed by call.
func (sc fileScope) mockCallChecks(call *ast.CallExpr, receivers map[string]bool) []Check {
	switch fn := unwrapIndex(call.Fun).(type) {
	case *ast.Ident:
		if fn.Name == newName && len(call.Args) == 1 && isMockTypeName(baseName(call.Args[0])) {
			return []Check{{Kind: kindBareMock, Expected: ""}}
		}

		if isMockConstructor(fn.Name) && passesT(call, receivers) {
			return []Check{{Kind: kindNewMock, Expected: ""}}
		}
	case *ast.SelectorExpr:
		return sc.selectorMockChecks(call, fn, receivers)
	}

	return nil
}

// bareMockChecks reports a composite literal of a mock type, which skips the constructor's cleanup assertions.
func bareMockChecks(lit *ast.CompositeLit) []Check {
	if lit.Type == nil || !isMockTypeName(baseName(lit.Type)) {
		return nil
	}

	return []Check{{Kind: kindBareMock, Expected: ""}}
}
