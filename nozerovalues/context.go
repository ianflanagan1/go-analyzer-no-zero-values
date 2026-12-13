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
	outermost := cur
	for {
		if _, ok := outermost.Parent().Node().(*ast.ParenExpr); !ok {
			return outermost
		}
		outermost = outermost.Parent()
	}
}

// exempt reports whether the zero-value expression at cur is compared,
// given to the blank identifier in a declaration, or a result operand
// allowed beside a failure.
func (c checker) exempt(cur inspector.Cursor) bool {
	return isCompared(cur) || isBlankValue(cur) || c.Failures.ReturnedBesideFailure(cur)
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
	operand := unparen(cur)
	switch p := operand.Parent().Node().(type) {
	case *ast.BinaryExpr:
		return p.Op == token.EQL || p.Op == token.NEQ
	case *ast.CaseClause:
		return operand.ParentEdgeKind() == edge.CaseClause_List
	}
	return false
}

// isBlankValue reports whether the expression at cur, or its address, is
// the value a var declaration gives the blank identifier, as in
// var _ Store = memStore{}.
func isBlankValue(cur inspector.Cursor) bool {
	value := cur
	for {
		p := value.Parent().Node()
		if u, ok := p.(*ast.UnaryExpr); ok && u.Op == token.AND {
			value = value.Parent()
			continue
		}
		if _, ok := p.(*ast.ParenExpr); ok {
			value = value.Parent()
			continue
		}
		break
	}
	ek, i := value.ParentEdge()
	spec, ok := value.Parent().Node().(*ast.ValueSpec)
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
	index := unparen(cur)
	switch p := index.Parent().Node().(type) {
	case *ast.AssignStmt:
		if index.ParentEdgeKind() == edge.AssignStmt_Lhs {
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
	place := unparen(cur)
	ek, i := place.ParentEdge()
	parent := place.Parent()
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
		return resultType(pass, parent, p, i)
	case *ast.CompositeLit:
		return elementType(literalUnder(pass, p), i)
	case *ast.KeyValueExpr:
		return keyValueType(pass, parent, p, ek)
	case *ast.SendStmt:
		if ek == edge.SendStmt_Value {
			return sentType(pass, p)
		}
	}
	return nil
}

// resultType returns the type of the result that operand i of the return
// ret, at cur, is given to, or nil when the function around it doesn't have
// one result for each operand.
func resultType(pass *analysis.Pass, cur inspector.Cursor, ret *ast.ReturnStmt, i int) types.Type {
	sig := enclosingSignature(pass, cur)
	if sig == nil || sig.Results().Len() != len(ret.Results) {
		return nil
	}
	return sig.Results().At(i).Type()
}

// sentType returns the type of the elements of the channel that send sends
// to, or nil when it can't tell.
func sentType(pass *analysis.Pass, send *ast.SendStmt) types.Type {
	if ch, ok := typeUnder(pass, send.Chan).(*types.Chan); ok {
		return ch.Elem()
	}
	return nil
}

// argType returns the type of the parameter that argument i of call is
// given to, or the type a conversion converts to. For a built-in function,
// which has no declared type, it returns only the element type that append
// adds an argument as.
func argType(pass *analysis.Pass, call *ast.CallExpr, i int) types.Type {
	if tv := pass.TypesInfo.Types[call.Fun]; tv.IsType() {
		return tv.Type
	}
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if b, builtin := pass.TypesInfo.Uses[id].(*types.Builtin); builtin {
			return builtinArgType(pass, b, call, i)
		}
	}
	sig, ok := typeUnder(pass, call.Fun).(*types.Signature)
	if !ok {
		return nil
	}
	if last := sig.Params().Len() - 1; sig.Variadic() && i >= last {
		return variadicType(sig.Params().At(last).Type(), call)
	}
	if i < sig.Params().Len() {
		return sig.Params().At(i).Type()
	}
	return nil
}

// builtinArgType returns the type that argument i of call, a call to the
// built-in b, is given to: for append, each argument after the slice is
// added as one of its elements, unless the call spreads a slice. It returns
// nil for every other built-in, none of which stores an argument it is given.
func builtinArgType(pass *analysis.Pass, b *types.Builtin, call *ast.CallExpr, i int) types.Type {
	if b.Name() != "append" || i == 0 || call.Ellipsis.IsValid() {
		return nil
	}
	if s, ok := typeUnder(pass, call.Args[0]).(*types.Slice); ok {
		return s.Elem()
	}
	return nil
}

// variadicType returns the type that an argument call gives its callee's
// variadic parameter, of type t, is given to: the slice's own, when the call
// spreads one, or its element's.
func variadicType(t types.Type, call *ast.CallExpr) types.Type {
	if call.Ellipsis.IsValid() {
		return t
	}
	if s, ok := t.Underlying().(*types.Slice); ok {
		return s.Elem()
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
