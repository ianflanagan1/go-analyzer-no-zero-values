// Package emptystruct makes values of struct types with no fields, which have only one value, and must pass.
package emptystruct

import "example.com/model"

type idle struct{}

type holder struct {
	I model.Idle
	N int
}

// Make makes values of fieldless structs in every way.
func Make(m map[string]idle, n int) (i idle) {
	var a model.Idle
	var p *idle
	var pp **model.Idle
	var b [2]idle
	_ = model.Idle{}
	_ = &idle{}
	_ = new(model.Idle)
	_ = make([]idle, n)
	_ = m["x"]
	_ = holder{N: 1}
	_, _, _, _ = a, b, p, pp
	return idle{}
}
