// Package nilpointer makes nil pointers to project types.
package nilpointer

import (
	"bytes"
	"fmt"

	"example.com/model"
	"other.org/thirdparty"
)

type local struct{ N int }

type idle struct{}

type servers []*model.Server

type holder struct {
	S    *model.Server
	Name string
}

func use(*model.Server) {}

// Make makes nil pointers to project types.
func Make(n int, m map[string]*model.Server) {
	var p *model.Server           // want `var p makes a nil \*model.Server: .*for absence return \(T, bool\), never a nil pointer`
	var pp **model.Server         // want `var pp makes a nil \*\*model.Server: `
	var l *local                  // want `var l makes a nil \*nilpointer.local: `
	var q *model.Server = nil     // want `nil \*model.Server: `
	q = nil                       // want `nil \*model.Server: `
	use(nil)                      // want `nil \*model.Server: `
	_ = append([]*model.Server{}, model.NewServerPtr(), nil) // want `nil \*model.Server: `
	_ = append(servers{}, nil) // want `nil \*model.Server: `
	_ = (*model.Server)(nil)      // want `nil \*model.Server: `
	_ = []*model.Server{nil}      // want `nil \*model.Server: `
	_ = holder{S: nil, Name: "x"} // want `nil \*model.Server: `
	_ = holder{Name: "x"}         // want `literal leaves out field S, a nil \*model.Server: `
	_ = make([]*model.Server, n)  // want `make fills the slice with nil \*model.Server values: `
	_ = [2]*model.Server{}        // want `array literal leaves out elements, each a nil \*model.Server: `
	var a [2]*model.Server        // want `var a makes a nil \*model.Server: `
	_ = m["x"]                    // want `map index read without comma-ok gives a nil \*model.Server for a missing key: `
	_ = new(*model.Server)        // want `new makes a nil \*model.Server: `
	ch := make(chan *model.Server, 1)
	ch <- nil // want `nil \*model.Server: `
	_, _, _, _, _ = p, pp, l, q, a
}

// Named names a pointer result.
func Named() (s *model.Server, err error) { // want `named result s starts as a nil \*model.Server: `
	return model.NewServerPtr(), nil
}

// Missing returns nil alone.
func Missing() *model.Server {
	return nil // want `nil \*model.Server: `
}

// Success returns nil beside a nil error.
func Success() (*model.Server, error) {
	return nil, nil // want `nil \*model.Server: `
}

// Pass returns nil beside failures, compares with nil, takes an address and makes pointers to other types, and must pass.
func Pass(p *model.Server, err error) (*model.Server, error) {
	if p == nil || nil != p {
		return nil, fmt.Errorf("pass: %w", err)
	}
	var zero *model.Server
	if err != nil {
		return zero, err
	}
	var b *bytes.Buffer
	var t *thirdparty.Server
	var i *idle
	var n *int
	_ = &model.Server{Host: "h", Port: 1}
	_ = []*model.Server{}
	_ = make([]*model.Server, 0)
	_ = append([]*model.Server{}, nil...)
	s, ok := map[string]*model.Server{}["x"]
	_, _, _, _, _, _ = b, t, i, n, s, ok
	return p, nil
}

// Find returns nil beside false.
func Find() (*model.Server, bool) { return nil, false }
