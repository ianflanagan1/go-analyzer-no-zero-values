// Package emptyliteral makes empty composite literals of project types.
package emptyliteral

import "example.com/model"

type local struct{ N int }

type pair [2]int

// Make makes empty literals of struct and array types.
func Make() {
	_ = model.Server{}      // want `zero value of model.Server: `
	_ = &model.Server{}     // want `zero value of model.Server: `
	_ = []model.Server{{}}  // want `zero value of model.Server: `
	_ = []*model.Server{{}} // want `zero value of model.Server: `
	_ = model.Ports{}       // want `zero value of model.Ports: `
	_ = model.Box[int]{}    // want `zero value of model.Box\[int\]: `
	_ = local{}             // want `zero value of emptyliteral.local: .*if a value of it that equals zero is meaningful, get it from the type's factory function`
	_ = pair{}              // want `zero value of emptyliteral.pair: `
}

// Filled makes literals that aren't zero values, and must pass.
func Filled(host string, port model.Port) {
	_ = model.Server{Host: host, Port: port}
	_ = model.Server{host, port}
	_ = model.NewServer(host, port)
	_ = model.Names{}
	_ = model.Registry{}
	_ = local{N: 1}
	_ = pair{1, 2}
}
