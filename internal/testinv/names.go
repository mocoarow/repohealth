package testinv

import (
	"errors"
	"go/ast"
	"go/token"
	"go/types"
)

var errImportNotRead = errors.New("imports are not read")

type noImporter struct{}

func (noImporter) Import(string) (*types.Package, error) {
	return nil, errImportNotRead
}

// resolver maps the identifiers of one file to the objects they declare or refer to.
// Imports are never read, so only names declared in the file resolve.
type resolver struct {
	*types.Info

	pkg *types.Package
	// fields holds the identifiers that name fields or selected members, which a scope lookup must not touch.
	fields map[*ast.Ident]bool
}

// resolveNames type-checks f and ignores the type errors that unread imports cause.
func resolveNames(fset *token.FileSet, f *ast.File) resolver {
	info := new(types.Info)
	info.Defs = map[*ast.Ident]types.Object{}
	info.Uses = map[*ast.Ident]types.Object{}
	info.Implicits = map[ast.Node]types.Object{}

	conf := new(types.Config)
	conf.Importer = noImporter{}
	conf.Error = func(error) {}

	pkg, _ := conf.Check(f.Name.Name, fset, []*ast.File{f}, info)

	return resolver{Info: info, pkg: pkg, fields: fieldIdents(f)}
}

// objectOf returns the object id declares or refers to, or nil when it does not resolve.
// The checker skips subexpressions it cannot type, so identifiers it left out are looked up in scope.
func objectOf(rs resolver, id *ast.Ident) types.Object {
	if obj := rs.Defs[id]; obj != nil {
		return obj
	}

	if obj := rs.Uses[id]; obj != nil {
		return obj
	}

	if rs.pkg == nil || rs.fields[id] {
		return nil
	}

	scope := rs.pkg.Scope().Innermost(id.Pos())
	if scope == nil {
		return nil
	}

	_, obj := scope.LookupParent(id.Name, id.Pos())

	return obj
}

// fieldIdents collects struct field names, selected members and the identifier keys of
// composite literals whose type is not a map type, including elided inner literals.
func fieldIdents(f *ast.File) map[*ast.Ident]bool {
	fields := map[*ast.Ident]bool{}
	elided := map[*ast.CompositeLit]ast.Expr{}

	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.SelectorExpr:
			fields[node.Sel] = true
		case *ast.StructType:
			for _, field := range node.Fields.List {
				for _, id := range field.Names {
					fields[id] = true
				}
			}
		case *ast.CompositeLit:
			markKeys(node, elided, fields)
		}

		return true
	})

	return fields
}

func markKeys(lit *ast.CompositeLit, elided map[*ast.CompositeLit]ast.Expr, fields map[*ast.Ident]bool) {
	typ := lit.Type
	if typ == nil {
		typ = elided[lit]
	}

	elem, isMap := elementType(typ)

	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if id, isIdent := kv.Key.(*ast.Ident); isIdent && !isMap {
				fields[id] = true
			}

			elt = kv.Value
		}

		if child, ok := elt.(*ast.CompositeLit); ok && child.Type == nil {
			elided[child] = elem
		}
	}
}

func elementType(typ ast.Expr) (ast.Expr, bool) {
	switch t := typ.(type) {
	case *ast.MapType:
		return t.Value, true
	case *ast.ArrayType:
		return t.Elt, false
	default:
		return nil, false
	}
}
