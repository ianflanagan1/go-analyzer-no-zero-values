// Package nilvalue uses nil as a project type.
package nilvalue

import (
	"fmt"

	"example.com/model"
)

type sink interface{ Put() }

type holder struct {
	H model.Handler
	S sink
}

func useHandler(model.Handler) {}

func useFunc(model.HandlerFunc) {}

func useNames(...model.Names) {}

// Make uses nil as a project type.
func Make() {
	useHandler(nil)            // want `zero value of model.Handler: `
	useFunc(nil)               // want `zero value of model.HandlerFunc: `
	useNames(nil)              // want `zero value of model.Names: `
	var h model.Handler = nil  // want `zero value of model.Handler: `
	h = nil                    // want `zero value of model.Handler: `
	_ = model.Names(nil)       // want `zero value of model.Names: `
	_ = holder{H: nil, S: nil} // want `zero value of model.Handler: ` `zero value of nilvalue.sink: `
	_ = []model.Registry{nil}  // want `zero value of model.Registry: `
	_ = holder{nil, nil}       // want `zero value of model.Handler: ` `zero value of nilvalue.sink: `
	_ = [1]sink{nil}           // want `zero value of nilvalue.sink: `
	_ = []sink{0: nil}         // want `zero value of nilvalue.sink: `
	_ = map[string]sink{"": nil} // want `zero value of nilvalue.sink: `
	_ = map[sink]int{nil: 1}   // want `zero value of nilvalue.sink: `
	ch := make(chan sink, 1)
	ch <- nil // want `zero value of nilvalue.sink: `
	_ = h
}

// Find returns a nil Handler with no failure beside it.
func Find() model.Handler {
	return nil // want `zero value of model.Handler: `
}

// Pass compares with nil and uses nil as built-in types, and must pass.
func Pass(h model.Handler, err error) (*model.Server, error) {
	if h == nil || nil != h {
		return nil, fmt.Errorf("pass: %w", err)
	}
	switch h {
	case nil:
	}
	var e error = nil
	_ = e
	useNames(nil...)
	defer panic(nil)
	return nil, fmt.Errorf("pass: %w", err)
}
