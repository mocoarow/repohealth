package source

import (
	"errors"
	"fmt"
	"go/ast"
	"go/types"
	"path"
	"strings"

	"github.com/mocoarow/repohealth/internal/config"
)

// ErrUnknownLang reports a language that has no short name, or a short name that is no language.
var ErrUnknownLang = errors.New("unknown language")

const (
	goName     = "go"
	scriptName = "ts"
)

const (
	// GoExt is the extension of Go source files.
	GoExt = ".go"
	// GoTestSuffix ends the name of Go test files.
	GoTestSuffix = "_test.go"
)

// Lang is the language of a source file.
type Lang int

const (
	_ Lang = iota
	// Go is Go source.
	Go
	// Script is TypeScript or JavaScript source.
	Script
)

// MarshalText returns the short name used in JSON.
func (l Lang) MarshalText() ([]byte, error) {
	switch l {
	case Go:
		return []byte(goName), nil
	case Script:
		return []byte(scriptName), nil
	default:
		return nil, fmt.Errorf("%w: %d", ErrUnknownLang, int(l))
	}
}

// UnmarshalText reads the short name MarshalText returns.
func (l *Lang) UnmarshalText(text []byte) error {
	switch string(text) {
	case goName:
		*l = Go
	case scriptName:
		*l = Script
	default:
		return fmt.Errorf("%w: %q", ErrUnknownLang, text)
	}

	return nil
}

// Kind is what a measured source file is.
type Kind struct {
	Lang Lang
	Test bool
}

// Classify reports what file is, and false when no measurement reads it.
func Classify(cfg config.Config, file string) (Kind, bool) {
	if _, ok := cfg.AreaOf(file); !ok {
		return Kind{Lang: 0, Test: false}, false
	}

	switch {
	case strings.HasSuffix(file, GoExt) && !ignoredByGo(path.Dir(file)):
		return Kind{Lang: Go, Test: strings.HasSuffix(file, GoTestSuffix)}, true
	case IsScript(file):
		base := path.Base(file)

		return Kind{Lang: Script, Test: strings.Contains(base, ".test.") || strings.Contains(base, ".spec.")}, true
	default:
		return Kind{Lang: 0, Test: false}, false
	}
}

// GoProduction reports whether file is a non-test Go source that measurements read.
func GoProduction(cfg config.Config, file string) bool {
	k, ok := Classify(cfg, file)

	return ok && k.Lang == Go && !k.Test
}

// IsGoProduction reports whether file is a non-test Go source that the go command reads, whatever the configuration:
// not under testdata, and neither the file nor a directory named with a leading dot or underscore.
func IsGoProduction(file string) bool {
	return path.Ext(file) == GoExt && !strings.HasSuffix(file, GoTestSuffix) &&
		!ignoredByGo(path.Dir(file)) && !hiddenName(path.Base(file))
}

// GoTest reports whether file is a Go test source that measurements read.
func GoTest(cfg config.Config, file string) bool {
	k, ok := Classify(cfg, file)

	return ok && k.Lang == Go && k.Test
}

// ScriptProduction reports whether file is a non-test script source that measurements read.
func ScriptProduction(cfg config.Config, file string) bool {
	k, ok := Classify(cfg, file)

	return ok && k.Lang == Script && !k.Test
}

// IsScript reports whether file has a TypeScript or JavaScript extension that measurements read.
func IsScript(file string) bool {
	switch path.Ext(file) {
	case ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs":
		return !strings.HasSuffix(file, ".d.ts")
	default:
		return false
	}
}

// GoFuncName returns the name of fn, qualified with its receiver type for a method.
func GoFuncName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}

	return GoMethodName(recvName(fn.Recv.List[0].Type), fn.Name.Name)
}

// GoDeclName returns the name of fn like GoFuncName, but names a pointer receiver as its base type.
func GoDeclName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}

	recv := ast.Unparen(fn.Recv.List[0].Type)
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}

	return GoMethodName(recvName(recv), fn.Name.Name)
}

// GoMethodName names the method of the receiver type recv as GoFuncName does.
func GoMethodName(recv, method string) string {
	return "(" + recv + ")." + method
}

func recvName(expr ast.Expr) string {
	expr = ast.Unparen(expr)

	switch t := expr.(type) {
	case *ast.StarExpr:
		return "*" + recvName(t.X)
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.IndexListExpr:
		return recvName(t.X)
	default:
		return types.ExprString(expr)
	}
}

func ignoredByGo(dir string) bool {
	for elem := range strings.SplitSeq(dir, "/") {
		if elem == "testdata" || (elem != "." && hiddenName(elem)) {
			return true
		}
	}

	return false
}

// hiddenName reports a directory or file name that the go command skips.
func hiddenName(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}
