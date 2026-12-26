// Command yup-shuf writes lines in a random order.
package main

import (
	"github.com/gloo-foo/cli"

	"github.com/yupsh/yup-shuf/program"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

func main() { cli.Main(program.New(), version, cli.ThisProcess()) }
