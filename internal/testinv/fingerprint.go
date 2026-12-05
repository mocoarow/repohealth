package testinv

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"strconv"
)

const (
	tokenSeparator = 0
	cloneHeader    = "package p\n\n"
	localPrefix    = "$"
	anonymous      = "_"
)

var errNoFunc = errors.New("no function in printed source")

// fingerprint hashes the tokens of fn; comments, line breaks and the names given by renameLocals
// do not affect it.
func fingerprint(fset *token.FileSet, fn *ast.FuncDecl) (string, error) {
	clone, err := cloneFunc(fset, fn)
	if err != nil {
		return "", err
	}

	renameLocals(clone.decl, resolveNames(clone.fset, clone.file))

	var buf bytes.Buffer
	if err := format.Node(&buf, clone.fset, clone.decl); err != nil {
		return "", fmt.Errorf("format %s: %w", fn.Name.Name, err)
	}

	h := sha256.New()

	for _, tok := range scanTokensMode(buf.Bytes(), true) {
		h.Write([]byte(tok.lit))
		h.Write([]byte{tokenSeparator})
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// cloneFunc round-trips fn through its printed form, which yields an AST that can be rewritten
// without touching the parsed file and carries no comments.
func cloneFunc(fset *token.FileSet, fn *ast.FuncDecl) (clonedFunc, error) {
	bare := *fn
	bare.Doc = nil

	var buf bytes.Buffer
	if err := format.Node(&buf, fset, &bare); err != nil {
		return clonedFunc{}, fmt.Errorf("print %s: %w", fn.Name.Name, err)
	}

	cloneSet := token.NewFileSet()

	f, err := parser.ParseFile(cloneSet, "", cloneHeader+buf.String(), 0)
	if err != nil {
		return clonedFunc{}, fmt.Errorf("reparse %s: %w", fn.Name.Name, err)
	}

	for _, decl := range f.Decls {
		if clone, ok := decl.(*ast.FuncDecl); ok {
			return clonedFunc{decl: clone, file: f, fset: cloneSet}, nil
		}
	}

	return clonedFunc{}, fmt.Errorf("clone %s: %w", fn.Name.Name, errNoFunc)
}

type clonedFunc struct {
	decl *ast.FuncDecl
	file *ast.File
	fset *token.FileSet
}

type renamer struct {
	fn     *ast.FuncDecl
	info   resolver
	guards map[*ast.Ident]types.Object
	names  map[types.Object]string
}

func (r renamer) objectOf(id *ast.Ident) types.Object {
	if obj, ok := r.guards[id]; ok {
		return obj
	}

	return objectOf(r.info, id)
}

func (r renamer) isLocal(obj types.Object) bool {
	if obj.Pos() < r.fn.Pos() || obj.Pos() >= r.fn.End() {
		return false
	}

	switch o := obj.(type) {
	case *types.Var:
		return !o.IsField()
	case *types.Const, *types.TypeName, *types.Label:
		return true
	default:
		return false
	}
}

func (r renamer) rename(id *ast.Ident, self types.Object) {
	obj := r.objectOf(id)

	switch {
	case obj == nil:
		return
	case obj == self:
		id.Name = anonymous
	case r.isLocal(obj):
		name, seen := r.names[obj]
		if !seen {
			name = localPrefix + strconv.Itoa(len(r.names)+1)
			r.names[obj] = name
		}

		id.Name = name
	}
}

// renameLocals renumbers the variables, constants, types and labels declared inside fn, in order
// of appearance, and gives fn and its self-references the anonymous name.
// The new names are not valid Go identifiers, so they cannot collide with outer names.
// Struct field names, selected members and the identifier keys of literals that are not maps stay unchanged.
func renameLocals(fn *ast.FuncDecl, info resolver) {
	r := renamer{
		fn:     fn,
		info:   info,
		guards: switchGuards(fn, info),
		names:  map[types.Object]string{},
	}
	self := info.Defs[fn.Name]

	ast.Inspect(fn, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			r.rename(id, self)
		}

		return true
	})

	fn.Name.Name = anonymous
}

// switchGuards maps the variable of a type switch guard, which has no object of its own, to the
// object of its first clause so that it is renamed together with its uses.
func switchGuards(fn *ast.FuncDecl, info resolver) map[*ast.Ident]types.Object {
	guards := map[*ast.Ident]types.Object{}

	ast.Inspect(fn, func(n ast.Node) bool {
		sw, ok := n.(*ast.TypeSwitchStmt)
		if !ok || len(sw.Body.List) == 0 {
			return true
		}

		assign, ok := sw.Assign.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != 1 {
			return true
		}

		if id, ok := assign.Lhs[0].(*ast.Ident); ok {
			if obj := info.Implicits[sw.Body.List[0]]; obj != nil {
				guards[id] = obj
			}
		}

		return true
	})

	return guards
}
