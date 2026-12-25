// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Command hikma is the entry point of the Hikma CLI.
package main

import (
	"fmt"
	"os"
)

// version is injected at link time, refer to go-build in the makefile.
var version = "development"

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println("hikma", version)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: hikma version")
	os.Exit(2)
}
