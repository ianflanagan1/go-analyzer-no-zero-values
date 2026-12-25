package nozerovalues

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/ast/inspector"
)

// checkConstant reports the expression e at cur when it is a zero constant
// of a project type, made by converting a literal zero, and returns whether
// it is a zero constant of a project type at all, so that its parts, which
// are too, aren't visited. A declared constant isn't made where it is
// declared or used: an enum's first variant is often 0.
func (c checker) checkConstant(cur inspector.Cursor, e ast.Expr) bool {
	if _, ok := e.(*ast.ParenExpr); ok {
		return false
	}
	tv, ok := c.Pass.TypesInfo.Types[e]
	if !ok || tv.Value == nil || !isZero(tv.Value) {
		return false
	}
	pt := c.projectType(tv.Type)
	if pt == nil {
		return false
	}
	if c.namesConstant(e) || inConstDecl(cur) || c.exempt(cur) {
		return true
	}
	c.reportZero(cur, e.Pos(), pt)
	return true
}

// checkTypeParamConversion reports a zero constant converted to a type
// parameter that a project type may instantiate, T(0). Such a conversion
// isn't a constant, so checkConstant doesn't see it.
func (c checker) checkTypeParamConversion(cur inspector.Cursor, call *ast.CallExpr) {
	tv := c.Pass.TypesInfo.Types[call.Fun]
	if !tv.IsType() || len(call.Args) != 1 {
		return
	}
	tp, ok := types.Unalias(tv.Type).(*types.TypeParam)
	if !ok || c.projectType(tp) == nil {
		return
	}
	v := c.Pass.TypesInfo.Types[call.Args[0]].Value
	if v == nil || !isZero(v) || c.exempt(cur) {
		return
	}
	c.reportZero(cur, call.Pos(), tp)
}

// namesConstant reports whether e is the name of a declared constant,
// qualified or not.
func (c checker) namesConstant(e ast.Expr) bool {
	var id *ast.Ident
	switch x := e.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	default:
		return false
	}
	obj, ok := c.Pass.TypesInfo.Uses[id].(*types.Const)
	return ok && obj.Name() != "iota"
}

func isZero(v constant.Value) bool {
	switch v.Kind() {
	case constant.Bool:
		return !constant.BoolVal(v)
	case constant.String:
		return constant.StringVal(v) == ""
	case constant.Int, constant.Float, constant.Complex:
		return constant.Sign(v) == 0
	case constant.Unknown:
		return false
	}
	return false
}

// checkNil reports nil given to a project type.
func (c checker) checkNil(cur inspector.Cursor, id *ast.Ident) {
	if _, ok := c.Pass.TypesInfo.Uses[id].(*types.Nil); !ok {
		return
	}
	target := nilTarget(c.Pass, cur)
	if target == nil {
		return
	}
	named := c.holds(target)
	if named == nil || c.exempt(cur) {
		return
	}
	c.reportZero(cur, id.Pos(), named)
}

// checkLiteral reports an empty struct or array literal of a project type,
// and a literal that leaves out a field or element holding a project zero.
func (c checker) checkLiteral(cur inspector.Cursor, lit *ast.CompositeLit) {
	t := literalType(c.Pass, lit)
	if t == nil {
		return
	}
	switch u := under(t).(type) {
	case *types.Struct:
		if c.checkEmpty(cur, lit, t) {
			return
		}
		c.checkMissingFields(lit, u)
	case *types.Array:
		if c.checkEmpty(cur, lit, t) {
			return
		}
		c.checkMissingElements(lit, u)
	}
}

// checkEmpty reports lit when it is an empty literal of the project type t,
// and returns whether it is one.
func (c checker) checkEmpty(cur inspector.Cursor, lit *ast.CompositeLit, t types.Type) bool {
	if len(lit.Elts) > 0 {
		return false
	}
	pt := c.projectType(t)
	if pt == nil {
		return false
	}
	if !c.exempt(cur) {
		c.reportZero(cur, lit.Pos(), pt)
	}
	return true
}

// checkMissingFields reports each field of st that the keyed or empty
// literal lit leaves out and whose type holds a project zero.
func (c checker) checkMissingFields(lit *ast.CompositeLit, st *types.Struct) {
	set, ok := keyedFields(lit)
	if !ok {
		return
	}
	for f := range st.Fields() {
		if set[f.Name()] || f.Name() == "_" {
			continue
		}
		if named := c.holds(f.Type()); named != nil {
			c.report(lit.Pos(), named, "literal leaves out field %s, a %s: set it, from its factory function",
				f.Name(), describe(named))
		}
	}
}

// keyedFields returns the names of the fields that the keyed or empty
// struct literal lit sets, and reports false when it isn't keyed, so sets
// every field.
func keyedFields(lit *ast.CompositeLit) (map[string]bool, bool) {
	set := map[string]bool{}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return nil, false
		}
		if id, ok := kv.Key.(*ast.Ident); ok {
			set[id.Name] = true
		}
	}
	return set, true
}

// checkMissingElements reports an array literal that leaves out elements
// whose type holds a project zero.
func (c checker) checkMissingElements(lit *ast.CompositeLit, arr *types.Array) {
	named := c.holds(arr.Elem())
	if named == nil {
		return
	}
	if c.countElements(lit) < arr.Len() {
		c.report(lit.Pos(), named, "array literal leaves out elements, each a %s: set every element, from its factory function",
			describe(named))
	}
}

// countElements returns how many elements the array literal lit sets: one
// with no index comes after the one before it.
func (c checker) countElements(lit *ast.CompositeLit) int64 {
	set := map[int64]bool{}
	next := int64(0)
	for _, elt := range lit.Elts {
		if i, ok := c.elementIndex(elt); ok {
			next = i
		}
		set[next] = true
		next++
	}
	return int64(len(set))
}

// elementIndex returns the index that elt, an element of an array literal,
// is written with, and reports false when it has none.
func (c checker) elementIndex(elt ast.Expr) (int64, bool) {
	kv, ok := elt.(*ast.KeyValueExpr)
	if !ok {
		return 0, false
	}
	v := c.Pass.TypesInfo.Types[kv.Key].Value
	if v == nil {
		return 0, false
	}
	i, exact := constant.Int64Val(constant.ToInt(v))
	if !exact {
		return 0, false
	}
	return i, true
}

// checkVarSpec reports each variable a var declaration declares with no
// value, of a type that holds a project zero, unless it is a local
// variable used only as a result operand allowed beside a failure.
func (c checker) checkVarSpec(spec *ast.ValueSpec) {
	if spec.Type == nil || len(spec.Values) > 0 {
		return
	}
	named := c.holds(c.Pass.TypesInfo.TypeOf(spec.Type))
	if named == nil {
		return
	}
	for _, name := range spec.Names {
		if v, ok := c.Pass.TypesInfo.Defs[name].(*types.Var); ok && v.Parent() != c.Pass.Pkg.Scope() && c.isOnlyReturned(v) {
			continue
		}
		c.report(name.Pos(), named,
			"var %s makes a %s: give it a value from a factory function, or use it only as a result beside an error known to be non-nil or a false ok in a return",
			name.Name, describe(named))
	}
}

// checkNamedResults reports each named result whose type holds a project
// zero.
func (c checker) checkNamedResults(ft *ast.FuncType) {
	if ft.Results == nil {
		return
	}
	for _, field := range ft.Results.List {
		named := c.holds(c.Pass.TypesInfo.TypeOf(field.Type))
		if named == nil {
			continue
		}
		for _, name := range field.Names {
			c.report(name.Pos(), named,
				"named result %s starts as a %s: leave the results unnamed and return a value from its factory function",
				name.Name, describe(named))
		}
	}
}

// checkBuiltinCall reports new(T) of a type that holds a project zero, and
// make of a slice whose elements hold one with a length that isn't the
// constant 0.
func (c checker) checkBuiltinCall(call *ast.CallExpr) {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return
	}
	b, ok := c.Pass.TypesInfo.Uses[id].(*types.Builtin)
	if !ok {
		return
	}
	switch b.Name() {
	case "new":
		c.checkNew(call)
	case "make":
		c.checkMake(call)
	}
}

func (c checker) checkNew(call *ast.CallExpr) {
	if len(call.Args) != 1 || !c.Pass.TypesInfo.Types[call.Args[0]].IsType() {
		return
	}
	if named := c.holds(c.Pass.TypesInfo.TypeOf(call.Args[0])); named != nil {
		c.report(call.Pos(), named, "new makes a %s: take the address of a value from its factory function", describe(named))
	}
}

func (c checker) checkMake(call *ast.CallExpr) {
	if len(call.Args) < 2 {
		return
	}
	s, ok := typeUnder(c.Pass, call.Args[0]).(*types.Slice)
	if !ok {
		return
	}
	named := c.holds(s.Elem())
	if named == nil {
		return
	}
	if v := c.Pass.TypesInfo.Types[call.Args[1]].Value; v != nil && constant.Sign(v) == 0 {
		return
	}
	c.report(call.Pos(), named,
		"make fills the slice with %s values: make it with length 0 and append values from its factory function", describe(named))
}

// checkMapIndex reports a map index read without comma-ok whose map's
// values hold a project zero.
func (c checker) checkMapIndex(cur inspector.Cursor, ix *ast.IndexExpr) {
	m, ok := typeUnder(c.Pass, ix.X).(*types.Map)
	if !ok {
		return
	}
	named := c.holds(m.Elem())
	if named == nil || !isMapRead(cur) || c.Failures.ReturnedBesideFailure(cur) {
		return
	}
	c.report(ix.Pos(), named,
		"map index read without comma-ok gives a %s for a missing key: read it as v, ok := m[k] and handle a missing key",
		describe(named))
}

// checkErrorVars reports each package-level error variable of the package
// that may be nil: one whose initial value isn't proved non-nil, or that
// code assigns to.
func (c checker) checkErrorVars() {
	for _, v := range c.Failures.NilableErrorVars {
		c.Pass.Reportf(v.Pos(),
			"package-level error variable %s may be nil: initialise it with errors.New or fmt.Errorf and never assign to it, "+
				"so that a zero value returned beside it is never taken for success", v.Name())
	}
}
