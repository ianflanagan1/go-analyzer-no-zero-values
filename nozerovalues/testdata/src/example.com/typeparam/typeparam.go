// Package typeparam makes zero values of type parameters, which a project type may instantiate.
package typeparam

import (
	"errors"

	"example.com/model"
	"other.org/thirdparty"
)

// Any declares a zero value of a type parameter that any type may instantiate.
func Any[T any]() {
	var zero T // want `var zero makes a zero T: `
	_ = zero
}

// Tilde converts zero constants to a type parameter that model.Port may instantiate.
func Tilde[T ~int](x T) T {
	y := T(0)   // want `zero value of T: `
	var z T = 0 // want `zero value of T: `
	return x + y + z
}

// Make makes slices of a type parameter.
func Make[T any](n int) []T {
	_ = make([]T, 0, n)
	return make([]T, n) // want `make fills the slice with zero T values`
}

// MakeNamed makes a slice of a type parameter whose core type is a slice.
func MakeNamed[S ~[]E, E any](n int) S {
	return make(S, n) // want `make fills the slice with zero E values`
}

// AppendNamed appends nil to a type parameter whose core type is a slice of pointers to a project type.
func AppendNamed[S ~[]*model.Server](s S) S {
	return append(s, nil) // want `nil \*model.Server: `
}

// AppendPointer appends nil to a slice of pointers to a type parameter.
func AppendPointer[T any](s []*T) []*T {
	return append(s, nil) // want `nil \*T: `
}

// AppendElement appends nil to a slice of a type parameter that a pointer to a project type may instantiate.
func AppendElement[P ~*model.Server](s []P) []P {
	return append(s, nil) // want `zero value of P: `
}

// AppendBuiltin appends nil to a type parameter whose core type is a slice of pointers to a built-in type.
func AppendBuiltin[S ~[]*int](s S) S {
	return append(s, nil)
}

// New makes a zero value of a type parameter with new.
func New[T any]() *T {
	return new(T) // want `new makes a zero T`
}

// Pointer declares a nil pointer to a type parameter.
func Pointer[T any]() {
	var p *T // want `var p makes a nil \*T: `
	_ = p
}

// Index reads a map of a type parameter without comma-ok.
func Index[T any](m map[string]T) {
	_ = m["k"] // want `map index read without comma-ok gives a zero T`
	v, ok := m["k"]
	_, _ = v, ok
}

// Named declares a named result of a type parameter.
func Named[T any]() (t T) { // want `named result t starts as a zero T`
	return t
}

// ProjectTerm declares a zero value of a type parameter whose type set holds a project type.
func ProjectTerm[T int | model.Port]() {
	var zero T // want `var zero makes a zero T: `
	_ = zero
}

// Struct makes an empty literal of a type parameter whose core type is a struct.
func Struct[T ~struct{ P int }]() T {
	return T{} // want `zero value of T: `
}

type shaped interface{ ~struct{ P int } }

// Embedded makes an empty literal of a type parameter whose constraint embeds the one that gives its core type.
func Embedded[T interface{ shaped }]() T {
	return T{} // want `zero value of T: `
}

// Comparable makes an empty literal of a type parameter whose constraint lists comparable before its core type.
func Comparable[T interface {
	comparable
	~struct{ P int }
}]() T {
	return T{} // want `zero value of T: `
}

// Beside returns a zero value of a type parameter beside an error checked to be non-nil.
func Beside[T any](err error) (T, error) {
	var zero T
	if err != nil {
		return zero, err
	}
	return zero, errors.New("none")
}

// Absent returns a zero value of a type parameter beside false.
func Absent[T any]() (T, bool) {
	var zero T
	return zero, false
}

// Basic declares a zero value of a type parameter that only built-in types instantiate.
func Basic[T int | string]() {
	var zero T
	_ = zero
}

// Narrowed declares a zero value of a type parameter whose type set an intersection narrows to int.
func Narrowed[T interface {
	~int | ~string
	int
}]() {
	var zero T
	_ = zero
}

// Foreign declares a zero value of a type parameter that only types from outside the module instantiate.
func Foreign[T int | thirdparty.Port]() {
	var zero T
	var p *T
	_, _ = zero, p
}

// Exact makes an empty literal of a type parameter that only an unnamed struct instantiates.
func Exact[T struct{ P int }]() T {
	return T{}
}
