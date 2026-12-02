package testinv

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

const (
	wantPrefix   = "want"
	expectPrefix = "expect"
	appendName   = "append"
)

type binding struct {
	name  string
	pos   token.Pos
	value ast.Expr
}

type tableRow struct {
	expr   ast.Expr
	fields []string
}

func isTableLit(lit *ast.CompositeLit) bool {
	switch typ := lit.Type.(type) {
	case *ast.ArrayType:
		return typ.Len == nil
	case *ast.MapType:
		return true
	default:
		return false
	}
}

func identExprs(ids []*ast.Ident) []ast.Expr {
	out := make([]ast.Expr, 0, len(ids))
	for _, id := range ids {
		out = append(out, id)
	}

	return out
}

func bindingsOf(names []ast.Expr, values []ast.Expr, pos token.Pos) []binding {
	out := []binding{}

	for i, name := range names {
		id, ok := name.(*ast.Ident)
		if !ok {
			continue
		}

		var value ast.Expr
		if len(values) == len(names) {
			value = values[i]
		}

		out = append(out, binding{name: id.Name, pos: pos, value: value})
	}

	return out
}

func packageBindings(f *ast.File) []binding {
	out := []binding{}

	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}

		for _, spec := range gen.Specs {
			if vs, ok := spec.(*ast.ValueSpec); ok {
				out = append(out, bindingsOf(identExprs(vs.Names), vs.Values, token.NoPos)...)
			}
		}
	}

	return out
}

func localBindings(fn *ast.FuncDecl) []binding {
	out := []binding{}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			out = append(out, bindingsOf(node.Lhs, node.Rhs, node.End())...)
		case *ast.ValueSpec:
			out = append(out, bindingsOf(identExprs(node.Names), node.Values, node.End())...)
		}

		return true
	})

	return out
}

func structTypes(f *ast.File) map[string]*ast.StructType {
	out := map[string]*ast.StructType{}

	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}

		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			if st, ok := ts.Type.(*ast.StructType); ok {
				out[ts.Name.Name] = st
			}
		}
	}

	return out
}

// resolve returns the value of the last binding of expr before at; non-identifiers resolve to themselves.
func resolve(expr ast.Expr, bindings []binding, at token.Pos) ast.Expr {
	id, ok := expr.(*ast.Ident)
	if !ok {
		return expr
	}

	var value ast.Expr

	best := token.Pos(-1)

	for _, b := range bindings {
		if b.name == id.Name && b.pos < at && b.pos >= best {
			value = b.value
			best = b.pos
		}
	}

	return value
}

func (sc fileScope) fieldNames(typ ast.Expr) []string {
	st, ok := typ.(*ast.StructType)
	if id, isIdent := typ.(*ast.Ident); isIdent {
		st, ok = sc.structs[id.Name]
	}

	if !ok {
		return nil
	}

	names := []string{}

	for _, field := range st.Fields.List {
		if len(field.Names) == 0 {
			names = append(names, "")
		}

		for _, id := range field.Names {
			names = append(names, id.Name)
		}
	}

	return names
}

func elemType(lit *ast.CompositeLit) ast.Expr {
	switch typ := lit.Type.(type) {
	case *ast.ArrayType:
		return typ.Elt
	case *ast.MapType:
		return typ.Value
	default:
		return nil
	}
}

func (sc fileScope) rowOf(elt ast.Expr, fields []string) tableRow {
	if row, ok := elt.(*ast.CompositeLit); ok && row.Type != nil {
		fields = sc.fieldNames(row.Type)
	}

	return tableRow{expr: elt, fields: fields}
}

func (sc fileScope) litRows(lit *ast.CompositeLit) []tableRow {
	fields := sc.fieldNames(elemType(lit))
	rows := make([]tableRow, 0, len(lit.Elts))

	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			elt = kv.Value
		}

		rows = append(rows, sc.rowOf(elt, fields))
	}

	return rows
}

func (sc fileScope) appendRows(call *ast.CallExpr, bindings []binding) []tableRow {
	id, ok := call.Fun.(*ast.Ident)
	if !ok || id.Name != appendName || len(call.Args) == 0 {
		return nil
	}

	rows := sc.rowsOf(resolve(call.Args[0], bindings, call.Pos()), bindings)
	spread := call.Ellipsis.IsValid()

	for _, arg := range call.Args[1:] {
		lit, isLit := arg.(*ast.CompositeLit)
		if !isLit {
			continue
		}

		if spread && isTableLit(lit) {
			rows = append(rows, sc.litRows(lit)...)
		} else if !spread {
			rows = append(rows, sc.rowOf(lit, nil))
		}
	}

	return rows
}

func (sc fileScope) rowsOf(expr ast.Expr, bindings []binding) []tableRow {
	switch x := expr.(type) {
	case *ast.CompositeLit:
		if isTableLit(x) {
			return sc.litRows(x)
		}
	case *ast.CallExpr:
		return sc.appendRows(x, bindings)
	}

	return nil
}

func rangedValues(fn *ast.FuncDecl, bindings []binding) []ast.Expr {
	values := []ast.Expr{}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if rng, ok := n.(*ast.RangeStmt); ok {
			if value := resolve(rng.X, bindings, rng.Pos()); value != nil {
				values = append(values, value)
			}
		}

		return true
	})

	return values
}

func returnedValues(fn *ast.FuncDecl) []ast.Expr {
	values := []ast.Expr{}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			values = append(values, node.Results...)
		}

		return true
	})

	return values
}

func (sc fileScope) tableRows(fn *ast.FuncDecl) []tableRow {
	bindings := slices.Concat(sc.bindings, localBindings(fn))
	values := slices.Concat(rangedValues(fn, bindings), returnedValues(fn))
	seen := map[ast.Expr]bool{}
	rows := []tableRow{}

	for _, value := range values {
		if seen[value] {
			continue
		}

		seen[value] = true
		rows = append(rows, sc.rowsOf(value, bindings)...)
	}

	return rows
}

func isWantField(name string) bool {
	lower := strings.ToLower(name)

	return strings.HasPrefix(lower, wantPrefix) || strings.HasPrefix(lower, expectPrefix)
}

func fieldValue(row tableRow, i int, elt ast.Expr) (string, ast.Expr, bool) {
	if kv, ok := elt.(*ast.KeyValueExpr); ok {
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return "", nil, false
		}

		return key.Name, kv.Value, true
	}

	if i < len(row.fields) {
		return row.fields[i], elt, true
	}

	return "", nil, false
}

func (sc fileScope) wantFields(rows []tableRow) []string {
	out := []string{}

	for _, row := range rows {
		lit, ok := row.expr.(*ast.CompositeLit)
		if !ok {
			continue
		}

		for i, elt := range lit.Elts {
			name, value, ok := fieldValue(row, i, elt)
			if ok && isWantField(name) {
				out = append(out, name+"="+sc.exprString(value))
			}
		}
	}

	return out
}
