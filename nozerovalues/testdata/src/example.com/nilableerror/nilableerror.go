// Package nilableerror returns zero values beside errors that may be nil.
package nilableerror

import (
	"errors"

	"example.com/model"
)

type store struct{ Err error }

func write() error { return nil }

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

// Reassigned assigns to the error after checking it.
func Reassigned(err error) (model.Server, error) {
	if err != nil {
		err = write()
		return model.Server{}, err // want `zero model.Server beside err, an error not known to be non-nil here: `
	}
	return model.NewServer("h", 1), nil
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
