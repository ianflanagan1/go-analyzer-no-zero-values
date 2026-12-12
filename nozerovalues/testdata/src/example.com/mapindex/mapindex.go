// Package mapindex reads maps of project types without comma-ok.
package mapindex

import "example.com/model"

func use(model.Server) {}

// Make reads map values without comma-ok.
func Make(m map[string]model.Server, ports map[string]model.Port, r model.Registry) {
	s := m["a"]     // want `map index read without comma-ok gives a zero model.Server for a missing key: `
	_ = m["a"].Host // want `map index read without comma-ok gives a zero model.Server for a missing key: `
	ports["a"]++    // want `map index read without comma-ok gives a zero model.Port for a missing key: `
	ports["a"] += 1 // want `map index read without comma-ok gives a zero model.Port for a missing key: `
	use(r["a"])     // want `map index read without comma-ok gives a zero model.Server for a missing key: `
	_ = s
}

// Pass reads with comma-ok, stores, and reads maps of other types, and must pass.
func Pass(m map[string]model.Server, ports map[string]model.Port, ints map[string]int) {
	s, ok := m["a"]
	var t, found = m["b"]
	m["c"] = s
	ports["a"], ports["b"] = 1, 2
	_ = ints["a"]
	delete(m, "a")
	_, _, _ = ok, t, found
}
