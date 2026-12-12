// Package model declares the types the other fixtures make zero values of.
package model

import "errors"

// ErrMissing is a sentinel other fixtures return beside zero values.
var ErrMissing = errors.New("missing")

// Server is a struct whose zero value isn't valid.
type Server struct {
	Host string
	Port Port
}

// NewServer builds a Server.
func NewServer(host string, port Port) Server { return Server{Host: host, Port: port} }

// NewServerPtr builds a pointer to a Server.
func NewServerPtr() *Server {
	s := NewServer("h", 1)
	return &s
}

// Port is a named int.
type Port int

// LogLevel is a named string.
type LogLevel string

// Enabled is a named bool.
type Enabled bool

// Handler is a named interface, whose zero value is nil.
type Handler interface{ Handle() }

// HandlerFunc is a named func, whose zero value is nil.
type HandlerFunc func()

// Names is a named slice, whose zero value is nil.
type Names []string

// Registry is a named map, whose zero value is nil.
type Registry map[string]Server

// Ports is a named array.
type Ports [2]Port

// Box is a generic struct.
type Box[T any] struct{ V T }

// Level is an enum whose first variant is 0.
type Level int

// The levels.
const (
	LevelDebug Level = iota
	LevelInfo
)

// Idle is a struct with no fields, which has only one value.
type Idle struct{}
