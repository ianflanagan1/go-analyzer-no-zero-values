package nozerovalues

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
)

// checker holds what reporting a package needs.
type checker struct {
	Pass *analysis.Pass
	// Failures tells whether a return's last operand says the call failed.
	Failures provenfailures.Result
	// OnlyReturned holds each variable that is used, and whose every use is
	// a result operand allowed beside a failure.
	OnlyReturned map[*types.Var]struct{}
}

func newChecker(pass *analysis.Pass, in *inspector.Inspector, res provenfailures.Result) checker {
	return checker{Pass: pass, Failures: res, OnlyReturned: onlyReturned(pass, in, res)}
}

// onlyReturned returns each variable used in the package whose every use
// is a result operand allowed beside a failure.
func onlyReturned(pass *analysis.Pass, in *inspector.Inspector, res provenfailures.Result) map[*types.Var]struct{} {
	used := map[*types.Var]struct{}{}
	elsewhere := map[*types.Var]struct{}{}
	for cur := range in.Root().Preorder((*ast.Ident)(nil)) {
		id, ok := cur.Node().(*ast.Ident)
		if !ok {
			continue
		}
		v, ok := pass.TypesInfo.Uses[id].(*types.Var)
		if !ok {
			continue
		}
		used[v] = struct{}{}
		if !res.ReturnedBesideFailure(cur) {
			elsewhere[v] = struct{}{}
		}
	}
	for v := range elsewhere {
		delete(used, v)
	}
	return used
}

// isOnlyReturned reports whether v is used, and every use of it is a
// result operand allowed beside a failure.
func (c checker) isOnlyReturned(v *types.Var) bool {
	_, ok := c.OnlyReturned[v]
	return ok
}

// projectType returns t when its zero value is a project zero: t is a
// named type the module declares that has more than one value, or a type
// parameter that such a type may instantiate. It returns nil otherwise.
func (c checker) projectType(t types.Type) types.Type {
	switch tt := types.Unalias(t).(type) {
	case *types.Named:
		obj := tt.Obj()
		if obj.Pkg() == nil || !c.inModule(obj.Pkg().Path()) {
			return nil
		}
		if st, ok := tt.Underlying().(*types.Struct); ok && st.NumFields() == 0 {
			return nil
		}
		return tt
	case *types.TypeParam:
		if iface, ok := tt.Constraint().Underlying().(*types.Interface); ok && c.allowsProject(iface) {
			return tt
		}
	}
	return nil
}

// allowsProject reports whether the type set of iface may hold a type
// whose zero value holds a project zero. A type set is the intersection of
// its interface's elements, so it may only when every element may: a
// union may when one of its terms may, and an interface with no elements
// other than methods, such as any or comparable, always may.
func (c checker) allowsProject(iface *types.Interface) bool {
	for t := range iface.EmbeddedTypes() {
		if !c.elementAllows(t) {
			return false
		}
	}
	return true
}

func (c checker) elementAllows(t types.Type) bool {
	if u, ok := types.Unalias(t).(*types.Union); ok {
		for term := range u.Terms() {
			if c.termAllows(term) {
				return true
			}
		}
		return false
	}
	if iface, ok := t.Underlying().(*types.Interface); ok {
		return c.allowsProject(iface)
	}
	return c.holds(t) != nil
}

// termAllows reports whether a term of a union may be a type whose zero
// value holds a project zero: ~T may be a project type with T's underlying
// type, and T may when it holds a project zero itself.
func (c checker) termAllows(term *types.Term) bool {
	return term.Tilde() || c.holds(term.Type()) != nil
}

// under returns the underlying type of t, or for a type parameter the
// underlying type of the first type in its type set, which every type in
// it shares when the parameter is used as a literal, sliced or indexed.
// It returns nil for a type parameter whose type set lists no types.
func under(t types.Type) types.Type {
	tp, ok := types.Unalias(t).(*types.TypeParam)
	if !ok {
		return t.Underlying()
	}
	iface, ok := tp.Constraint().Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	return firstTermUnder(iface)
}

// firstTermUnder returns the underlying type of the first type that an
// element of iface lists, or nil when none lists one.
func firstTermUnder(iface *types.Interface) types.Type {
	for t := range iface.EmbeddedTypes() {
		if u := elementUnder(t); u != nil {
			return u
		}
	}
	return nil
}

// elementUnder returns the underlying type of the first type that t, an
// element of an interface, lists: a union's first term, or, for an embedded
// interface, the first its own elements list, or t itself. It returns nil
// for an interface that lists none, such as comparable.
func elementUnder(t types.Type) types.Type {
	if u, ok := types.Unalias(t).(*types.Union); ok {
		for term := range u.Terms() {
			return term.Type().Underlying()
		}
	}
	if inner, ok := t.Underlying().(*types.Interface); ok {
		return firstTermUnder(inner)
	}
	return t.Underlying()
}

// holds returns the type whose zero value the zero value of t holds: t
// itself when it is a project type, a type parameter one may instantiate,
// or an unnamed pointer to either (*Server, **Server, *T), the element of an array of one or more, or what a field of an
// unnamed struct holds. It returns nil when there is none.
func (c checker) holds(t types.Type) types.Type {
	if pt := c.projectType(t); pt != nil {
		return pt
	}
	switch u := types.Unalias(t).(type) {
	case *types.Pointer:
		if c.pointsToProject(u) {
			return u
		}
	case *types.Array:
		if u.Len() > 0 {
			return c.holds(u.Elem())
		}
	case *types.Struct:
		return c.fieldHolds(u)
	}
	return nil
}

// fieldHolds returns what the first field of st whose zero value holds a
// project zero holds, or nil when none does.
func (c checker) fieldHolds(st *types.Struct) types.Type {
	for f := range st.Fields() {
		if named := c.holds(f.Type()); named != nil {
			return named
		}
	}
	return nil
}

// pointsToProject reports whether p points, through any number of
// pointers, to a project type or a type parameter one may instantiate.
func (c checker) pointsToProject(p *types.Pointer) bool {
	switch e := types.Unalias(p.Elem()).(type) {
	case *types.Pointer:
		return c.pointsToProject(e)
	default:
		return c.projectType(e) != nil
	}
}

// inModule reports whether the package at path is in the analyzed
// package's module, or, when that has no path, shares its import path's
// first element.
func (c checker) inModule(path string) bool {
	if m := c.Pass.Module; m != nil && m.Path != "" {
		return path == m.Path || strings.HasPrefix(path, m.Path+"/")
	}
	return firstElement(path) == firstElement(c.Pass.Pkg.Path())
}

func firstElement(path string) string {
	first, _, _ := strings.Cut(path, "/")
	return first
}

// typeName names t qualified by its package's name, as config.Port.
func typeName(t types.Type) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Name() })
}

// describe names the zero value of t, a type holds returned: a zero
// config.Port, or a nil *config.Server.
func describe(t types.Type) string {
	if _, ok := t.(*types.Pointer); ok {
		return "nil " + typeName(t)
	}
	return "zero " + typeName(t)
}

// report reports a diagnostic at pos about the zero value of t, a type
// holds returned, ending with the fix that applies to every form: where a
// meaningful zero comes from, or what to use for absence in place of a nil
// pointer.
func (c checker) report(pos token.Pos, t types.Type, format string, args ...any) {
	tail := "if a value of it that equals zero is meaningful, get it from the type's factory function"
	switch t.(type) {
	case *types.Pointer:
		tail = "for absence return (T, bool), never a nil pointer"
	case *types.TypeParam:
		tail = "a project type may instantiate " + typeName(t) + ", so take its values from the caller"
	}
	c.Pass.Reportf(pos, "%s; %s", fmt.Sprintf(format, args...), tail)
}

// reportZero reports the expression at cur, at pos, that is the zero value
// of t, a type holds returned. Beside an error that may be nil, it says how
// to prove the error non-nil.
func (c checker) reportZero(cur inspector.Cursor, pos token.Pos, t types.Type) {
	if operand, ok := c.Failures.UnprovedError(cur); ok {
		c.report(pos, t, "%s beside %s, an error not known to be non-nil here: %s",
			describe(t), types.ExprString(operand), provenfailures.ProveHint(operand))
		return
	}
	if _, ok := t.(*types.Pointer); ok {
		c.report(pos, t,
			"%s: get the value from a factory function, or make it only as a result beside an error known to be non-nil or a false ok in a return",
			describe(t))
		return
	}
	c.report(pos, t,
		"zero value of %s: build it with its factory function, or make it only as a result beside an error known to be non-nil or a false ok in a return",
		typeName(t))
}
