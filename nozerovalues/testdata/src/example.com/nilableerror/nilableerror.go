// Package nilableerror returns zero values beside errors that may be nil.
package nilableerror

import (
	"errors"
	"fmt"

	"example.com/model"
)

type store struct{ Err error }

func write() error { return nil }

func reset(p *error) { *p = nil }

var errUnset error // want `package-level error variable errUnset may be nil: `

var errMade = write() // want `package-level error variable errMade may be nil: `

var errMoved = errors.New("moved") // want `package-level error variable errMoved may be nil: `

// Move assigns to a package-level error variable.
func Move() { errMoved = nil }

// Param returns nil beside an error parameter that nothing checks.
func Param(err error) (model.Handler, error) {
	return nil, err // want `zero model.Handler beside err, an error not known to be non-nil here: `
}

// Unchecked returns an empty literal beside an error it never checked.
func Unchecked() (model.Server, error) {
	err := write()
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// Call returns an empty literal beside a call that may return nil.
func Call() (model.Server, error) {
	return model.Server{}, write() // want `zero model.Server beside write\(\), an error not known to be non-nil here: assign it to a variable and test that != nil before this return`
}

// Joined returns beside errors.Join, which returns nil when every error is nil.
func Joined(err error) (model.Port, error) {
	return 0, errors.Join(err) // want `zero model.Port beside errors.Join\(err\), an error not known to be non-nil here: `
}

// EqualNil returns beside an error that its check proved nil.
func EqualNil(err error) (model.Server, error) {
	if err == nil {
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// ElseOfNotNil returns beside an error in the else of a check that it isn't nil.
func ElseOfNotNil(err error) (model.Server, error) {
	if err != nil {
		return model.NewServer("h", 1), nil
	} else {
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
}

// Or returns beside an error whose check is one side of an or.
func Or(ok bool, err error) (model.Server, error) {
	if ok || err != nil {
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// Reassigned assigns to the error after checking it.
func Reassigned(err error) (model.Server, error) {
	if err != nil {
		err = write()
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// Captured checks an error that a function literal assigns to.
func Captured(err error) (model.Server, error) {
	clear := func() { err = nil }
	if err != nil {
		clear()
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// Address checks an error whose address is taken.
func Address(err error) (model.Server, error) {
	if err != nil {
		reset(&err)
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// Inner checks an error outside the function literal that returns it.
func Inner(err error) func() (model.Server, error) {
	if err != nil {
		return func() (model.Server, error) {
			return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
		}
	}
	return nil
}

// Field returns beside a field checked to be non-nil.
func Field(s store) (model.Server, error) {
	if s.Err != nil {
		return model.Server{}, s.Err // want `zero model.Server beside s.Err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// Unset returns beside a package-level error variable that may be nil.
func Unset() (model.Server, error) {
	return model.Server{}, errUnset // want `zero model.Server beside errUnset, an error not known to be non-nil here: `
}

// Moved returns beside a package-level error variable that code assigns to.
func Moved() (model.Server, error) {
	return model.Server{}, errMoved // want `zero model.Server beside errMoved, an error not known to be non-nil here: `
}

// ZeroVar returns a zero variable beside an error that nothing checks.
func ZeroVar(err error) (model.Server, error) {
	var zero model.Server // want `var zero makes a zero model.Server: `
	return zero, err
}

// Index returns a map index beside an error that nothing checks.
func Index(m map[string]model.Server, err error) (model.Server, error) {
	return m["k"], err // want `map index read without comma-ok gives a zero model.Server`
}

// JoinedUnproved returns beside errors.Join where one side of the or proves nothing.
func JoinedUnproved(ok bool, a, b error) (model.Server, error) {
	if a != nil || ok {
		return model.Server{}, errors.Join(a, b) // want `zero model.Server beside errors.Join\(a, b\), an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// JoinedOther returns beside errors.Join of an error other than the one checked.
func JoinedOther(a, b error) (model.Server, error) {
	if a != nil {
		return model.Server{}, errors.Join(b) // want `zero model.Server beside errors.Join\(b\), an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

func maybe(err error) error {
	if err != nil {
		return fmt.Errorf("maybe: %w", err)
	}
	return nil
}

// Helper returns beside a call to a function of the package that may return nil.
func Helper(err error) (model.Server, error) {
	return model.Server{}, maybe(err) // want `zero model.Server beside maybe\(err\), an error not known to be non-nil here: `
}

func log() {}

// EarlyNoExit returns after a check that it is nil whose body doesn't leave.
func EarlyNoExit(err error) (model.Server, error) {
	if err == nil {
		log()
	}
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: test err != nil before this return`
}

// EarlyWrongWay returns after a check that leaves when the error isn't nil.
func EarlyWrongWay(err error) (model.Server, error) {
	if err != nil {
		return model.NewServer("h", 1), nil
	}
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// EarlyReassigned assigns to the error after an early check.
func EarlyReassigned(err error) (model.Server, error) {
	if err == nil {
		return model.NewServer("h", 1), nil
	}
	err = write()
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// EarlyLoopReassigned assigns to the error later in a loop after its early check.
func EarlyLoopReassigned(err error, n int) (model.Server, error) {
	if err == nil {
		return model.NewServer("h", 1), nil
	}
	for i := range n {
		if i > 0 {
			return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
		}
		err = write()
	}
	return model.NewServer("h", 1), nil
}

// EarlyGoto may jump past its early check.
func EarlyGoto(err error, skip bool) (model.Server, error) {
	if skip {
		goto done
	}
	if err == nil {
		return model.NewServer("h", 1), nil
	}
done:
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// EarlyAnd returns after an early check that the error and something else are nil.
func EarlyAnd(ok bool, err error) (model.Server, error) {
	if ok && err == nil {
		return model.NewServer("h", 1), nil
	}
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// DefinedMaybeNil returns beside a local variable one assignment of which may be nil.
func DefinedMaybeNil(n int) (model.Server, error) {
	err := errors.New("defined")
	if n > 0 {
		err = write()
	}
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// DeclaredNil returns beside a local variable declared with no value.
func DeclaredNil() (model.Server, error) {
	var err error
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

func pair() (int, error) { return 0, nil }

// DefinedPair returns beside an error a call returns beside another result.
func DefinedPair() (model.Server, error) {
	_, err := pair()
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// TaggedNoNilCase returns in the default of a switch on the error with no nil case.
func TaggedNoNilCase(err error) (model.Server, error) {
	switch err {
	case errMoved:
		return model.NewServer("h", 1), nil
	default:
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
}

// TaggedNilListed returns in a case of a switch on the error that lists nil.
func TaggedNilListed(err error) (model.Server, error) {
	switch err {
	case nil, errUnset:
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// TaglessFallthrough falls into a case that checks the error from a case that found it nil.
func TaglessFallthrough(err error) (model.Server, error) {
	switch {
	case err == nil:
		fallthrough
	case err != nil:
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
}

// TaggedFallthrough falls into the default of a switch on the error from its nil case.
func TaggedFallthrough(err error) (model.Server, error) {
	switch err {
	case nil:
		fallthrough
	default:
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
}

// DefinedCaptured returns beside a variable that a function literal sets to nil.
func DefinedCaptured() (model.Server, error) {
	err := errors.New("defined")
	clear := func() { err = nil }
	clear()
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}

// EarlyInnerBlock returns from a block after an early check inside a block that has ended.
func EarlyInnerBlock(err error, n int) (model.Server, error) {
	if n > 0 {
		if err == nil {
			return model.NewServer("h", 1), nil
		}
	}
	return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
}
