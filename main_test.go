package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
	}, []clitest.Case{
		{Args: []string{"two"}, Stdin: stdin, Stdout: "x y\n"},
		{Stdin: "a\n", Stdout: "a\n"},
		{Args: []string{"-i", "7-7"}, Stdin: stdin, Stdout: "7\n"},
		{Args: []string{"-n1", "-e", "a"}, Stdin: stdin, Stdout: "a\n"},
		{Args: []string{"-n0", "one"}, Stdin: stdin},
		{Args: []string{"--seed", "1", "two"}, Stdin: stdin, Stdout: "x y\n"},
		{Args: []string{"-i", "x"}, Stdin: stdin, Stderr: "invalid value", Status: 1},
		{Args: []string{"-i", "1-x"}, Stdin: stdin, Stderr: "invalid value", Status: 1},
		{Args: []string{"--seed", "x"}, Stdin: stdin, Stderr: "invalid value", Status: 1},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
