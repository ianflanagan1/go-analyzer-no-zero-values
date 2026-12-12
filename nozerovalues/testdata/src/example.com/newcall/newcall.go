// Package newcall calls new on project types.
package newcall

import "example.com/model"

type local struct{ N int }

// Make calls new on project types.
func Make() {
	_ = new(model.Server)  // want `new makes a zero model.Server: `
	_ = new([2]model.Port) // want `new makes a zero model.Port: `
	_ = new(local)         // want `new makes a zero newcall.local: `
}

// Pass calls new on other types and on values, and must pass.
func Pass() {
	_ = new(int)
	_ = new(model.Port(3))
	_ = new([]model.Server)
}
