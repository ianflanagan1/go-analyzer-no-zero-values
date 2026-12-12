// Package missingfield makes literals that leave out fields and elements of project types.
package missingfield

import "example.com/model"

type endpoint struct {
	Name   string
	Server model.Server
	Ports  [2]model.Port
}

type wrapper struct {
	model.Server
	Label string
}

type padded struct {
	_ model.Port
	N int
}

// Make leaves out fields and elements.
func Make(host string) {
	_ = model.Server{Host: host}   // want `literal leaves out field Port, a zero model.Port: `
	_ = endpoint{Name: "a"}        // want `leaves out field Server, a zero model.Server: ` `leaves out field Ports, a zero model.Port: `
	_ = struct{ P model.Port }{}   // want `leaves out field P, a zero model.Port: `
	_ = wrapper{Label: "x"}        // want `leaves out field Server, a zero model.Server: `
	_ = []model.Server{{Host: ""}} // want `leaves out field Port, a zero model.Port: `
	_ = [3]model.Port{1}           // want `array literal leaves out elements, each a zero model.Port: `
	_ = [3]model.Port{2: 1}        // want `array literal leaves out elements, each a zero model.Port: `
	_ = [2]model.Port{}            // want `array literal leaves out elements, each a zero model.Port: `
}

// Pass sets every field and element that holds a project type, and must pass.
func Pass(host string, p model.Port) {
	_ = model.Server{Host: host, Port: p}
	_ = model.Server{host, p}
	_ = endpoint{Name: "a", Server: model.NewServer(host, p), Ports: [2]model.Port{p, p}}
	_ = [...]model.Port{p, p}
	_ = [2]model.Port{1: p, 0: p}
	_ = struct{ N int }{}
	_ = padded{N: 1}
	_ = []model.Port{}
}
