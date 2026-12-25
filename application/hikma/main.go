// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Command hikma is the Hikma command line in Go.
package main

import (
	"fmt"
	"os"
)

// version is filled in by the linker. See the target go-build in the makefile.
var version = "development"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println("hikma", version)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: hikma version")
	os.Exit(2)
}
