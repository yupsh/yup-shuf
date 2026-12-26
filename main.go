// Command yup-shuf writes lines in a random order.
package main

import (
	"strconv"
	"strings"

	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-shuf"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `shuf [OPTION]... [FILE]...
shuf -e [OPTION]... [ARG]...
shuf -i LO-HI [OPTION]...

Write a random permutation of the input lines to standard output.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "shuf",
		Summary:  "generate random permutations",
		Synopsis: synopsis,
		Build:    build,
		Flags: []cli.Flag[command.Settings]{
			cli.Int[command.ShufCount]("head-count", "n", "output at most COUNT lines"),
			cli.Parsed("input-range", "i", "treat each number LO through HI as an input line", integers),
			cli.Switch[command.Settings]("echo", "e", "treat each ARG as an input line"),
			cli.Parsed("seed", "", "seed the shuffle for the same output in each run", seed),
		},
	}
}

// integers returns the option for a range such as 1-10.
func integers(text cli.Value) (command.Option, error) {
	low, high, _ := strings.Cut(string(text), "-")
	first, err := strconv.Atoi(low)
	if err != nil {
		return nil, err
	}
	last, err := strconv.Atoi(high)
	return command.ShufRange(command.ShufBound(first), command.ShufBound(last)), err
}

// seed returns the option for the text of a seed.
func seed(text cli.Value) (command.Option, error) {
	number, err := strconv.ParseInt(string(text), 10, 64)
	return command.ShufSeed(number), err
}

// build reads the lines from the operands with -e, and else from the files.
func build(inv cli.Invocation[command.Settings]) (cli.Source, cli.Command, error) {
	if !inv.Has("echo") {
		return inv.Input(), command.Shuf(inv.Options...), nil
	}
	return cli.Words(inv.Operands), command.Shuf(inv.Options...), nil
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
