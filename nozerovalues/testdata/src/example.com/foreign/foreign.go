// Package foreign makes zero values of built-in, standard-library, and third-party types, and must pass.
package foreign

import (
	"bytes"
	"time"

	"other.org/thirdparty"
)

// Make makes zero values of types the project doesn't declare.
func Make(m map[string]thirdparty.Server) {
	var b bytes.Buffer
	var n int
	var s thirdparty.Server
	var e error = nil
	var bp *bytes.Buffer = nil
	var tp *thirdparty.Server
	_ = time.Time{}
	_ = thirdparty.Server{}
	_ = thirdparty.Port(0)
	_ = new(thirdparty.Server)
	_ = make([]thirdparty.Server, 3)
	_ = m["x"]
	_ = struct{ P thirdparty.Port }{}
	_, _, _, _, _, _ = b, n, s, e, bp, tp
}
