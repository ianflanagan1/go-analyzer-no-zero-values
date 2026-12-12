// Package nonnilerror returns zero values beside errors proved non-nil, and must pass.
package nonnilerror

import (
	"errors"
	"fmt"

	"example.com/model"
)

type notFound struct{}

func (*notFound) Error() string { return "not found" }

var errMissing = errors.New("missing")

var errWrapped = fmt.Errorf("wrapped: %w", errMissing)

var errAlias = errWrapped

var errConcrete error = &notFound{}

// Guarded returns beside an error checked to be non-nil.
func Guarded(err error) (model.Server, error) {
	if err != nil {
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// New returns beside errors.New.
func New() (model.Server, error) { return model.Server{}, errors.New("new") }

// Sentinels returns beside package-level error variables with non-nil values.
func Sentinels(n int) (model.Server, error) {
	switch n {
	case 0:
		return model.Server{}, errMissing
	case 1:
		return model.Server{}, errWrapped
	case 2:
		return model.Server{}, errAlias
	}
	return model.Server{}, errConcrete
}

// OtherPackage returns beside a sentinel of another package in the module.
func OtherPackage() (model.Server, error) { return model.Server{}, model.ErrMissing }

// ZeroVar returns a zero variable only beside errors proved non-nil.
func ZeroVar(err error) (model.Server, error) {
	var zero model.Server
	if err != nil {
		return zero, err
	}
	return zero, errMissing
}

// Joined returns beside errors.Join of errors that a check proved one of non-nil.
func Joined(a, b error) (model.Server, error) {
	if a != nil || b != nil {
		return model.Server{}, errors.Join(a, b)
	}
	return model.NewServer("h", 1), nil
}

func wrongType(path string) error { return fmt.Errorf("%s: wrong type", path) }

func wrapIf(err error) error {
	if err != nil {
		return fmt.Errorf("wrapped: %w", err)
	}
	return errMissing
}

func retry(n int) error {
	if n == 0 {
		return errMissing
	}
	return retry(n - 1)
}

var errBuilt = wrongType("built")

// Helper returns beside calls to functions of the package whose every return is a non-nil error.
func Helper(err error, n int) (model.Server, error) {
	switch n {
	case 0:
		return model.Server{}, wrongType("p")
	case 1:
		return model.Server{}, wrapIf(err)
	case 2:
		return model.Server{}, retry(n)
	}
	return model.Server{}, errBuilt
}

// EarlyReturn returns beside an error after a check that returns early when it is nil.
func EarlyReturn(err error) (model.Server, error) {
	if err == nil {
		return model.NewServer("h", 1), nil
	}
	return model.Server{}, err
}

// Defined returns beside a local variable every assignment of which is non-nil.
func Defined(n int) (model.Server, error) {
	err := errors.New("defined")
	if n > 0 {
		err = fmt.Errorf("n is %d", n)
	}
	return model.Server{}, err
}

// TaggedDefault returns in the default of a switch on the error that has a nil case.
func TaggedDefault(err error) (model.Server, error) {
	switch err {
	case nil:
		return model.NewServer("h", 1), nil
	default:
		return model.Server{}, err
	}
}
