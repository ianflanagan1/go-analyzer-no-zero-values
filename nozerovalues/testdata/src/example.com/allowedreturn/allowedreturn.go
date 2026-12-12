// Package allowedreturn returns zero values beside failures, and must pass.
package allowedreturn

import (
	"errors"
	"fmt"

	"example.com/model"
)

// Load returns an empty literal beside a new error.
func Load(fail bool) (model.Server, error) {
	if fail {
		return model.Server{}, errors.New("failed")
	}
	return model.NewServer("h", 1), nil
}

// LoadPort returns an untyped 0 beside a wrapped error.
func LoadPort(err error) (model.Port, error) {
	if err != nil {
		return 0, fmt.Errorf("port: %w", err)
	}
	return 1, nil
}

// LoadHandler returns nil beside an error checked to be non-nil.
func LoadHandler(err error) (model.Handler, error) {
	if err != nil {
		return nil, err
	}
	return nil, errors.New("no handler")
}

// LoadNames returns nil beside an error checked to be non-nil.
func LoadNames(err error) (model.Names, error) {
	if err != nil {
		return nil, err
	}
	return model.Names{}, nil
}

// Find returns an empty literal beside false.
func Find() (model.Server, bool) { return model.Server{}, false }

// Generic returns a zero type parameter beside an error checked to be non-nil.
func Generic[T any](err error) (T, error) {
	var zero T
	if err != nil {
		return zero, err
	}
	return zero, errors.New("none")
}

// Zero returns a variable used only as a result beside an error.
func Zero(err error) (model.Server, error) {
	var zero model.Server
	if err != nil {
		return zero, err
	}
	return zero, fmt.Errorf("again: %w", err)
}

// Paren returns a parenthesised empty literal beside an error.
func Paren() (model.Server, error) { return (model.Server{}), errors.New("paren") }

// Three returns two zero values beside an error.
func Three() (model.Server, model.Port, error) {
	return model.Server{}, model.Port(0), errors.New("three")
}

// Closure returns a zero value beside an error from a function literal.
func Closure() {
	f := func(err error) (model.Ports, error) {
		if err != nil {
			return model.Ports{}, err
		}
		return model.Ports{1, 2}, nil
	}
	_ = f
}
