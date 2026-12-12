// Command go-analyzer-no-zero-values runs the nozerovalues analyzer. Run it on the pattern ./... to
// read the module's own packages, test files among them.
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/ianflanagan1/go-analyzer-no-zero-values/nozerovalues"
)

func main() {
	singlechecker.Main(nozerovalues.NewAnalyzer())
}
