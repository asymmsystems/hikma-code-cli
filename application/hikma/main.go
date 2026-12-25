// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Command hikma is the entry point of the Hikma CLI.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/asymmsystems/hikma-code-cli/internal/wiring"
)

// version is injected at link time, refer to go-build in the makefile.
var version = "development"

// Exit statuses, as per ADR-0011.
const (
	success = 0
	gap     = 1 // only with --strict
	failure = 2
)

const usage = `usage: hikma <command>

  validate [--strict] [--all]   Report what is missing in the concern of the current folder
  version                       Print the version
`

func main() {
	os.Exit(run(os.Args[1:], wiring.Standard(), os.Stdout, os.Stderr))
}

// run executes a command and returns the exit status.
func run(args []string, managers wiring.Assembly, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errOut, usage)
		return failure
	}
	switch args[0] {
	case "validate":
		return validate(args[1:], managers.Validate, out, errOut)
	case "version":
		fmt.Fprintln(out, "hikma", version)
		return success
	}
	fmt.Fprintf(errOut, "hikma: unknown command %q\n%s", args[0], usage)
	return failure
}
