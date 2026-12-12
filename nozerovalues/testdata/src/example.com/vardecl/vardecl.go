// Package vardecl declares variables of project types without values.
package vardecl

import (
	"bytes"

	"example.com/model"
)

type local struct{ N int }

var global model.Server // want `var global makes a zero model.Server: `

// Make declares variables without values.
func Make() {
	var s model.Server           // want `var s makes a zero model.Server: `
	var a [2]model.Port          // want `var a makes a zero model.Port: `
	var x struct{ P model.Port } // want `var x makes a zero model.Port: `
	var l local                  // want `var l makes a zero vardecl.local: `
	var h, g model.Handler       // want `var h makes a zero model.Handler: ` `var g makes a zero model.Handler: `
	_, _, _, _, _, _ = s, a, x, l, h, g
}

// Pass declares variables of slice, map, built-in, and standard-library types, and variables with values, and must pass.
func Pass() {
	var b bytes.Buffer
	var n int
	var e [0]model.Port
	var servers []model.Server
	var m map[string]model.Server
	var s = model.NewServer("h", 1)
	_, _, _, _, _, _ = b, n, e, servers, m, s
}
