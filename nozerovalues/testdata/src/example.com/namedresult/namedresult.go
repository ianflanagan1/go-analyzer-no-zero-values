// Package namedresult names results of project types.
package namedresult

import "example.com/model"

// Load names a Server result.
func Load() (s model.Server, err error) { // want `named result s starts as a zero model.Server: `
	return model.NewServer("h", 1), nil
}

// Parse names a Port result.
func Parse() (p model.Port, ok bool) { // want `named result p starts as a zero model.Port: `
	return 1, true
}

// Closure names a result of a function literal.
func Closure() {
	f := func() (h model.Handler) { // want `named result h starts as a zero model.Handler: `
		return h
	}
	_ = f
}

// Pass names results of other types, and must pass.
func Pass() (n int, err error) {
	return 0, nil
}

type loader interface {
	Load() (s model.Server, err error)
}

type loadFunc func() (s model.Server, err error)
