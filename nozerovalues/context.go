package nozerovalues

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
)

// unparen returns the cursor of the outermost parenthesised expression
// around the expression at cur, or cur when there is none.
func unparen(cur inspector.Cursor) inspector.Cursor {
	for {
		if _, ok := cur.Parent().Node().(*ast.ParenExpr); !ok {
			return cur
		}
		cur = cur.Parent()
	}
}

// exempt reports whether the zero-value expression at cur is compared,
// given to the blank identifier in a declaration, or a result operand
// allowed beside a failure.
func (c checker) exempt(cur inspector.Cursor) bool {
	return isCompared(cur) || isBlankValue(cur) || c.Failures.isAllowedReturn(cur)
}

// enclosingSignature returns the signature of the innermost function
// declaration or literal around cur, or nil when there is none.
func enclosingSignature(pass *analysis.Pass, cur inspector.Cursor) *types.Signature {
	for f := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		switch n := f.Node().(type) {
		case *ast.FuncDecl:
			if fn, ok := pass.TypesInfo.Defs[n.Name].(*types.Func); ok {
				return fn.Signature()
			}
			return nil
		case *ast.FuncLit:
			sig, _ := pass.TypesInfo.TypeOf(n).(*types.Signature)
			return sig
		}
	}
	return nil
}

// isCompared reports whether the expression at cur is an operand of == or
// !=, or a value a switch case compares with.
func isCompared(cur inspector.Cursor) bool {
	cur = unparen(cur)
	switch p := cur.Parent().Node().(type) {
	case *ast.BinaryExpr:
		return p.Op == token.EQL || p.Op == token.NEQ
	case *ast.CaseClause:
		return cur.ParentEdgeKind() == edge.CaseClause_List
	}
	return false
}

// isBlankValue reports whether the expression at cur, or its address, is
// the value a var declaration gives the blank identifier, as in
// var _ Store = memStore{}.
func isBlankValue(cur inspector.Cursor) bool {
	for {
		p := cur.Parent().Node()
		if u, ok := p.(*ast.UnaryExpr); ok && u.Op == token.AND {
			cur = cur.Parent()
			continue
		}
		if _, ok := p.(*ast.ParenExpr); ok {
			cur = cur.Parent()
			continue
		}
		break
	}
	ek, i := cur.ParentEdge()
	spec, ok := cur.Parent().Node().(*ast.ValueSpec)
	return ok && ek == edge.ValueSpec_Values && i < len(spec.Names) && spec.Names[i].Name == "_"
}

// inConstDecl reports whether cur is inside a const declaration.
func inConstDecl(cur inspector.Cursor) bool {
	for d := range cur.Enclosing((*ast.GenDecl)(nil)) {
		if g, ok := d.Node().(*ast.GenDecl); ok {
			return g.Tok == token.CONST
		}
	}
	return false
}

// isMapRead reports whether the map index at cur is read without comma-ok:
// not stored to with = and not the one value of a two-value assignment or
// declaration.
func isMapRead(cur inspector.Cursor) bool {
	cur = unparen(cur)
	switch p := cur.Parent().Node().(type) {
	case *ast.AssignStmt:
		if cur.ParentEdgeKind() == edge.AssignStmt_Lhs {
			return p.Tok != token.ASSIGN && p.Tok != token.DEFINE
		}
		return len(p.Lhs) != 2 || len(p.Rhs) != 1
	case *ast.ValueSpec:
		return len(p.Names) != 2 || len(p.Values) != 1
	}
	return true
}

// nilTarget returns the type that the nil at cur is given to, or nil when
// it can't tell. go/types leaves nil untyped, so this reads the context.
func nilTarget(pass *analysis.Pass, cur inspector.Cursor) types.Type {
	cur = unparen(cur)
	ek, i := cur.ParentEdge()
	parent := cur.Parent()
	switch p := parent.Node().(type) {
	case *ast.CallExpr:
		if ek == edge.CallExpr_Args {
			return argType(pass, p, i)
		}
	case *ast.AssignStmt:
		if ek == edge.AssignStmt_Rhs && len(p.Lhs) == len(p.Rhs) {
			return pass.TypesInfo.TypeOf(p.Lhs[i])
		}
	case *ast.ValueSpec:
		if p.Type != nil {
			return pass.TypesInfo.TypeOf(p.Type)
		}
	case *ast.ReturnStmt:
		if sig := enclosingSignature(pass, cur); sig != nil && sig.Results().Len() == len(p.Results) {
			return sig.Results().At(i).Type()
		}
	case *ast.CompositeLit:
		return elementType(literalUnder(pass, p), i)
	case *ast.KeyValueExpr:
		return keyValueType(pass, parent, p, ek)
	case *ast.SendStmt:
		if ch, ok := typeUnder(pass, p.Chan).(*types.Chan); ok && ek == edge.SendStmt_Value {
			return ch.Elem()
		}
	}
	return nil
}

// argType returns the type of the parameter that argument i of call is
// given to, or the type a conversion converts to.
func argType(pass *analysis.Pass, call *ast.CallExpr, i int) types.Type {
	if tv := pass.TypesInfo.Types[call.Fun]; tv.IsType() {
		return tv.Type
	}
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if _, builtin := pass.TypesInfo.Uses[id].(*types.Builtin); builtin {
			return nil
		}
	}
	sig, ok := typeUnder(pass, call.Fun).(*types.Signature)
	if !ok {
		return nil
	}
	n := sig.Params().Len()
	if sig.Variadic() && i >= n-1 {
		last := sig.Params().At(n - 1).Type()
		if call.Ellipsis.IsValid() {
			return last
		}
		if s, ok := last.Underlying().(*types.Slice); ok {
			return s.Elem()
		}
		return nil
	}
	if i < n {
		return sig.Params().At(i).Type()
	}
	return nil
}

// keyValueType returns the type of the key or value of the key-value pair
// kv, which the cursor parent holds, in its composite literal.
func keyValueType(pass *analysis.Pass, parent inspector.Cursor, kv *ast.KeyValueExpr, ek edge.Kind) types.Type {
	lit, ok := parent.Parent().Node().(*ast.CompositeLit)
	if !ok {
		return nil
	}
	u := literalUnder(pass, lit)
	if ek == edge.KeyValueExpr_Key {
		if m, ok := u.(*types.Map); ok {
			return m.Key()
		}
		return nil
	}
	if _, ok := u.(*types.Struct); ok {
		if id, ok := kv.Key.(*ast.Ident); ok {
			if f, ok := pass.TypesInfo.Uses[id].(*types.Var); ok {
				return f.Type()
			}
		}
		return nil
	}
	return elementType(u, -1)
}

// elementType returns the type of element i of a literal of underlying
// type u: field i of a struct, or the element of an array, slice or map.
func elementType(u types.Type, i int) types.Type {
	switch t := u.(type) {
	case *types.Struct:
		if i >= 0 && i < t.NumFields() {
			return t.Field(i).Type()
		}
	case *types.Array:
		return t.Elem()
	case *types.Slice:
		return t.Elem()
	case *types.Map:
		return t.Elem()
	}
	return nil
}

// literalType returns the type of lit, through the pointer an elided &T{}
// has.
func literalType(pass *analysis.Pass, lit *ast.CompositeLit) types.Type {
	t := pass.TypesInfo.TypeOf(lit)
	if t == nil {
		return nil
	}
	if p, ok := under(t).(*types.Pointer); ok {
		t = p.Elem()
	}
	return t
}

// literalUnder returns the underlying type of lit's type, or nil.
func literalUnder(pass *analysis.Pass, lit *ast.CompositeLit) types.Type {
	if t := literalType(pass, lit); t != nil {
		return under(t)
	}
	return nil
}

func typeUnder(pass *analysis.Pass, e ast.Expr) types.Type {
	t := pass.TypesInfo.TypeOf(e)
	if t == nil {
		return nil
	}
	return under(t)
}
