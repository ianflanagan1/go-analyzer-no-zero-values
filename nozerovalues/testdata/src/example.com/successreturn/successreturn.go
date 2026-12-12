// Package successreturn returns zero values that no failure stands beside.
package successreturn

import "example.com/model"

type myErr struct{}

func use(model.Server) {}

// Success returns an empty literal beside a nil error.
func Success() (model.Server, error) {
	return model.Server{}, nil // want `zero value of model.Server: `
}

// Found returns an empty literal beside true.
func Found() (model.Server, bool) {
	return model.Server{}, true // want `zero value of model.Server: `
}

// Unknown returns an empty literal beside an ok that may be true.
func Unknown(ok bool) (model.Server, bool) {
	return model.Server{}, ok // want `zero value of model.Server: `
}

// Single returns a zero Port alone.
func Single() model.Port {
	return 0 // want `zero value of model.Port: `
}

// Pointer returns the address of an empty literal beside an error.
func Pointer(err error) (*model.Server, error) {
	return &model.Server{}, err // want `zero value of model.Server: `
}

// Handler returns nil beside a nil error.
func Handler() (model.Handler, error) {
	return nil, nil // want `zero value of model.Handler: `
}

// Escapes uses a zero variable before returning it beside an error.
func Escapes(err error) (model.Server, error) {
	var zero model.Server // want `var zero makes a zero model.Server: `
	use(zero)
	return zero, err
}

// Inner returns an empty literal from a function literal with no error result.
func Inner(err error) (model.Server, error) {
	f := func() model.Server {
		return model.Server{} // want `zero value of model.Server: `
	}
	return f(), err
}

// NotError returns an empty literal beside a result that isn't of type error.
func NotError(err *myErr) (model.Server, *myErr) {
	return model.Server{}, err // want `zero value of model.Server: `
}
