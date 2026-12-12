package testfiles

import (
	"testing"

	"example.com/model"
)

func TestSomething(t *testing.T) {
	_ = model.Server{} // want `zero value of model.Server: `
}
