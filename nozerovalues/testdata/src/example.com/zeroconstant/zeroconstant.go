// Package zeroconstant makes zero constants of project types.
package zeroconstant

import "example.com/model"

type level int

const (
	debug level = iota
	info
)

type stage int

const (
	_ stage = iota
	first
	second
)

const defaultPort model.Port = 0

const untypedZero = 0

func usePort(model.Port) {}

// Make makes zero constants.
func Make() {
	_ = model.Port(0)        // want `zero value of model.Port: `
	_ = model.LogLevel("")   // want `zero value of model.LogLevel: `
	_ = model.Enabled(false) // want `zero value of model.Enabled: `
	_ = (model.Port(0))      // want `zero value of model.Port: `
	_ = level(0)             // want `zero value of zeroconstant.level: `
	var p model.Port = 0     // want `zero value of model.Port: `
	usePort(0)               // want `zero value of model.Port: `
	_ = model.Server{"h", 0} // want `zero value of model.Port: `
	_ = []model.Port{1, 0}   // want `zero value of model.Port: `
	_ = p
}

// Pass makes constants that aren't zero, declares and names constants whose value is zero, and compares with zero, and must pass.
func Pass(p model.Port) {
	_ = model.Port(8080)
	_ = model.LogLevel("debug")
	_ = model.Enabled(true)
	usePort(1)
	usePort(defaultPort)
	usePort(untypedZero)
	_ = model.LevelDebug
	_, _, _, _ = debug, info, first, second
	_ = p == 0
	_ = 0 != p
	switch p {
	case 0:
	}
}
