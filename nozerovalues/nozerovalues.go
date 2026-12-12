// Package nozerovalues reports code that makes the zero value of a type the
// project declares, except as a result returned beside a failure.
//
// A project type is a named type declared in the module of the package
// being analyzed: one whose package path is the module path, or starts with
// it and a slash. A package in no module with a path, as analysistest gives
// every package, has none to compare with, so there a project type is one
// whose package path has the same first element as the analyzed package's.
// Built-in, standard-library and other modules' types, pointers, and
// struct types with no fields, which have only one value, are never project
// types. A type holds a project zero when it is a project type, a type
// parameter whose constraint allows a type that holds one (any type
// parameter with a method-only constraint or a ~ term does), an unnamed
// pointer to either, through any number of pointers (*Server, **Server,
// *T), whose zero is nil, an array of one or more elements that hold one,
// or an unnamed struct with a field that holds one. Pointers to
// built-in, standard-library and other modules' types, and to struct types
// with no fields, hold none.
//
// It reports:
//   - an expression of a project type that is its zero value: an empty
//     struct or array literal (T{}, also &T{}), a literal zero converted to
//     it (Port(0), an untyped 0 given to a Port), and nil given to it or
//     to a pointer to it, (*Server)(nil) among them;
//   - a literal that leaves out a field, or an array element, that holds a
//     project zero;
//   - var x T, new(T) and a named result, where T holds a project zero;
//   - make of a slice whose elements hold a project zero, with a length
//     that isn't the constant 0;
//   - a map index of a map whose values hold a project zero, read without
//     comma-ok;
//   - a package-level error variable that may be nil.
//
// An empty literal, zero constant, nil or map index is allowed as a result
// operand of a return, other than the last, in a function whose last result
// is an error that the return proves non-nil, as the proven-failures
// library (github.com/ianflanagan1/go-facts-proven-failures) proves it (a value of a concrete type,
// errors.New, fmt.Errorf, a helper of the package, a sentinel, or a local
// variable that an enclosing check proves non-nil), or a bool that is the
// literal false, so a function reports absence with (T, bool), never a nil
// pointer. new(T) and &T{} aren't nil, so the pointers they make aren't
// reported, though new(T) makes a zero T. A local var x T is allowed when every use of x is such an operand.
// Comparing with a zero constant or nil makes nothing and isn't reported,
// and neither is a value given to the blank identifier in a var or const
// declaration, the idiom for checking that a type implements an interface.
// A declared constant isn't reported where it is declared or used, since an
// enum's first variant is often 0, and neither is an empty slice or map
// literal, which isn't the zero value, nil.
//
// No type is exempt for having a meaningful zero: a value of it that equals
// zero comes from the type's factory function, like any other value.
//
// It reports in every package it is run on except the standard library's,
// whose code is the language's own implementation.
package nozerovalues

import (
	"errors"
	"flag"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
)

// NewAnalyzer returns the analyzer. provenfailuresAnalyzer is the analyzer
// provenfailures.NewAnalyzer returns. A program that runs this analyzer
// beside others built on proven-failures passes each of them the same one,
// so that it works out its proofs once.
func NewAnalyzer(provenfailuresAnalyzer *analysis.Analyzer) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:             "nozerovalues",
		Doc:              `reports code that makes the zero value of a type the module declares, except as a result returned beside a failure`,
		Requires:         []*analysis.Analyzer{inspect.Analyzer, provenfailuresAnalyzer},
		URL:              "",
		Flags:            *flag.NewFlagSet("nozerovalues", flag.ContinueOnError),
		RunDespiteErrors: false,
		ResultType:       nil,
		FactTypes:        nil,
		Run: func(pass *analysis.Pass) (any, error) {
			if isStandard(pass) {
				return nil, nil
			}
			in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
			if !ok {
				return nil, nil
			}
			res, ok := pass.ResultOf[provenfailuresAnalyzer].(provenfailures.Result)
			if !ok {
				return nil, errors.New("nozerovalues: no provenfailures result")
			}
			c := newChecker(pass, in, res)
			in.Root().Inspect(nil, c.visit)
			c.checkErrorVars()
			return nil, nil
		},
	}
}

// isStandard reports whether the package being analyzed is the standard
// library's, or one of its tests: one in no module with a path, whose
// import path's first element has no dot, once the .test that names a
// generated test main is set aside. A driver gives a standard-library
// package no module, or one with no path: analysistest gives every package
// a module with no path, so a test for nil alone would analyze the
// standard library. A package in a module, even one whose path has no dot,
// is analyzed, and so is one in no module whose path has a dot.
func isStandard(pass *analysis.Pass) bool {
	first, _, _ := strings.Cut(strings.TrimSuffix(pass.Pkg.Path(), ".test"), "/")
	inModule := pass.Module != nil && pass.Module.Path != ""
	return !inModule && !strings.Contains(first, ".")
}

// visit reports what the node at cur makes, and returns whether to visit
// its children: not those of a zero constant, whose parts are constants of
// the same type.
func (c checker) visit(cur inspector.Cursor) bool {
	switch n := cur.Node().(type) {
	case *ast.ValueSpec:
		c.checkVarSpec(n)
	case *ast.FuncDecl:
		if n.Body != nil {
			c.checkNamedResults(n.Type)
		}
	case *ast.FuncLit:
		c.checkNamedResults(n.Type)
	case *ast.CallExpr:
		c.checkBuiltinCall(n)
		c.checkTypeParamConversion(cur, n)
	case *ast.IndexExpr:
		c.checkMapIndex(cur, n)
	case *ast.CompositeLit:
		c.checkLiteral(cur, n)
	case *ast.Ident:
		c.checkNil(cur, n)
	}
	if e, ok := cur.Node().(ast.Expr); ok {
		return !c.checkConstant(cur, e)
	}
	return true
}
