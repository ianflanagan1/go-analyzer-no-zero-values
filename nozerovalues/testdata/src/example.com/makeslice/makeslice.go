// Package makeslice makes slices with zero elements of project types.
package makeslice

import "example.com/model"

type servers []model.Server

// Make makes slices with a length.
func Make(n int) {
	_ = make([]model.Server, 3)    // want `make fills the slice with zero model.Server values: `
	_ = make([]model.Server, n, n) // want `make fills the slice with zero model.Server values: `
	_ = make(servers, n)           // want `make fills the slice with zero model.Server values: `
	_ = make([][2]model.Port, n)   // want `make fills the slice with zero model.Port values: `
}

// Pass makes empty slices, maps, channels and slices of other types, and must pass.
func Pass(n int) {
	_ = make([]model.Server, 0)
	_ = make([]model.Server, 0, n)
	_ = make(map[string]model.Server, n)
	_ = make([]int, n)
	_ = make(chan model.Server, n)
	_ = make(model.Names, n)
}
