// Package nonnilerror returns zero values beside errors proved non-nil, and must pass.
package nonnilerror

import (
	"errors"
	"fmt"
	"io"

	"example.com/model"
)

type notFound struct{}

func (*notFound) Error() string { return "not found" }

var errMissing = errors.New("missing")

var errWrapped = fmt.Errorf("wrapped: %w", errMissing)

var errAlias = errWrapped

var errConcrete error = &notFound{}

func write() error { return nil }

func find() *notFound { return nil }

// Guarded returns beside an error checked to be non-nil.
func Guarded(err error) (model.Server, error) {
	if err != nil {
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// GuardedInit returns beside an error declared and checked in the if.
func GuardedInit() (model.Names, error) {
	if err := write(); err != nil {
		return nil, err
	}
	return model.Names{}, nil
}

// NilFirst checks the error with nil on the left.
func NilFirst(err error) (model.Server, error) {
	if nil != err {
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// Conjunction checks the error as one side of an and.
func Conjunction(ok bool, err error) (model.Server, error) {
	if ok && (err != nil) {
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// Else returns beside an error in the else of a check that it is nil.
func Else(err error) (model.Server, error) {
	if err == nil {
		return model.NewServer("h", 1), nil
	} else {
		return model.Server{}, err
	}
}

// ElseOr returns in the else of an or with a check that the error is nil.
func ElseOr(ok bool, err error) (model.Server, error) {
	if err == nil || ok {
		return model.NewServer("h", 1), nil
	} else {
		return model.Server{}, err
	}
}

// Not checks the error under a negation.
func Not(err error) (model.Server, error) {
	if !(err == nil) {
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// Switch checks the error in a case of a switch with no tag.
func Switch(err error) (model.Server, error) {
	switch {
	case err != nil:
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// Nested returns from deeper inside the checked branch.
func Nested(err error, n int) (model.Server, error) {
	if err != nil {
		for range n {
			if n > 1 {
				return model.Server{}, err
			}
		}
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// WrittenOutside assigns to the error only outside the checked branch.
func WrittenOutside() (model.Server, error) {
	err := write()
	if err != nil {
		return model.Server{}, err
	}
	err = write()
	return model.NewServer("h", 1), err
}

// As returns beside an error that errors.As matched, which nil never does.
func As(err error) (model.Server, error) {
	var nf *notFound
	if errors.As(err, &nf) {
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// Is returns beside an error that errors.Is matched to a non-nil sentinel.
func Is(err error) (model.Server, error) {
	if errors.Is(err, errMissing) {
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// New returns beside errors.New.
func New() (model.Server, error) { return model.Server{}, errors.New("new") }

// Errorf returns beside fmt.Errorf.
func Errorf(err error) (model.Port, error) { return 0, fmt.Errorf("port: %w", err) }

// Concrete returns beside a value of a concrete error type.
func Concrete() (model.Server, error) { return model.Server{}, &notFound{} }

// TypedNil returns beside a nil pointer of a concrete type, which makes a non-nil error.
func TypedNil() (model.Server, error) { return model.Server{}, find() }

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

// Stdlib returns beside a sentinel of the standard library.
func Stdlib() (model.Server, error) { return model.Server{}, io.EOF }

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

// JoinedNew returns beside errors.Join with an argument that is never nil.
func JoinedNew(err error) (model.Server, error) {
	return model.Server{}, errors.Join(err, errors.New("joined"))
}

// JoinedElse returns beside errors.Join in the else of a check that both are nil.
func JoinedElse(a, b error) (model.Server, error) {
	if a == nil && b == nil {
		return model.NewServer("h", 1), nil
	} else {
		return model.Server{}, errors.Join(a, b)
	}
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

// EarlyContinue returns beside an error after a check that continues when it is nil.
func EarlyContinue(errs []error) (model.Server, error) {
	for _, err := range errs {
		if err == nil {
			continue
		}
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}

// EarlyPanic returns beside an error after a check that panics when it is nil.
func EarlyPanic(err error) (model.Port, error) {
	if err == nil {
		panic("no error")
	}
	return 0, err
}

// EarlyNested returns from a block after an early check in the block around it.
func EarlyNested(err error, n int) (model.Server, error) {
	if err == nil {
		return model.NewServer("h", 1), nil
	}
	if n > 0 {
		return model.Server{}, err
	}
	return model.Server{}, err
}

// EarlyOr returns beside an error after an early check that it, or something else, is nil.
func EarlyOr(ok bool, err error) (model.Server, error) {
	if ok || err == nil {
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

// DefinedVar returns beside a variable declared with a non-nil value and copied.
func DefinedVar() (model.Server, error) {
	var err error = &notFound{}
	copied := err
	return model.Server{}, copied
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

// TaggedSentinel returns in a case of a switch on the error that lists only sentinels.
func TaggedSentinel(err error) (model.Server, error) {
	switch err {
	case errMissing, errWrapped:
		return model.Server{}, err
	}
	return model.NewServer("h", 1), nil
}
