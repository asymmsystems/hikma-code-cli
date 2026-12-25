// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package architecture tests that each layer imports only the layers that it may import.
package architecture

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// layer is one row of the rules.
type layer struct {
	folder string
	may    []string // the layers that it may import
	pure   bool     // a pure layer touches no file, no process and no network
}

var layers = []layer{
	{folder: "application", may: []string{"internal/wiring", "internal/framework"}},
	{folder: "internal/wiring", may: []string{"internal/service", "internal/framework"}},
	{folder: "internal/service/manager", may: []string{"internal/framework"}, pure: true},
	{folder: "internal/service/engine", may: []string{"internal/framework"}, pure: true},
	{folder: "internal/service/accessor", may: []string{"internal/framework"}},
	{folder: "internal/framework", may: []string{"internal/framework"}, pure: true},
	{folder: "internal/architecture"},
}

// outside is what a pure layer may not import from the standard library.
var outside = []string{"database", "embed", "net", "os", "syscall"}

// in says whether a package is the folder itself or lies below it.
func in(pkg, folder string) bool {
	return pkg == folder || strings.HasPrefix(pkg, folder+"/")
}

// violations returns the faults of one package. Its own imports are relative to the module.
func violations(pkg string, own, other []string) []string {
	i := slices.IndexFunc(layers, func(l layer) bool { return in(pkg, l.folder) })
	if i < 0 {
		return []string{pkg + " is in no layer"}
	}
	var faults []string
	for _, to := range own {
		if to != pkg && !slices.ContainsFunc(layers[i].may, func(folder string) bool { return in(to, folder) }) {
			faults = append(faults, pkg+" must not import "+to)
		}
	}
	for _, to := range other {
		if layers[i].pure && slices.ContainsFunc(outside, func(name string) bool { return in(to, name) }) {
			faults = append(faults, pkg+" must not import "+to)
		}
	}
	return faults
}

// TestTheRules gives the rules a few imports that are right and wrong.
func TestTheRules(t *testing.T) {
	for _, c := range []struct {
		pkg, imports string
		want         bool // true when the import is allowed
	}{
		{"application/hikma", "internal/wiring", true},
		{"application/hikma", "internal/service/engine", false},
		{"internal/wiring", "internal/service/accessor/git", true},
		{"internal/service/manager", "internal/framework/contract/access", true},
		{"internal/service/manager", "internal/service/accessor/git", false},
		{"internal/service/engine", "internal/service/manager", false},
		{"internal/service/accessor/git", "internal/service/accessor/filesystem", false},
		{"internal/framework/contract/data", "internal/service/engine", false},
		{"internal/other", "internal/framework/common", false},
	} {
		if got := len(violations(c.pkg, []string{c.imports}, nil)) == 0; got != c.want {
			t.Errorf("%s imports %s: allowed is %v, want %v", c.pkg, c.imports, got, c.want)
		}
	}
	if len(violations("internal/service/engine", nil, []string{"os/exec"})) == 0 {
		t.Error("an engine may start a process")
	}
	if len(violations("internal/service/accessor/git", nil, []string{"os/exec"})) != 0 {
		t.Error("an accessor may not start a process")
	}
}

// split separates the imports of this module from all others.
func split(module string, imports []string) (own, other []string) {
	for _, path := range imports {
		if inside, found := strings.CutPrefix(path, module+"/"); found {
			own = append(own, inside)
		} else {
			other = append(other, path)
		}
	}
	return own, other
}

// TestTheModule applies the rules to every package of this module. A test file keeps to its layer too,
// but it may read files, also in a pure layer.
func TestTheModule(t *testing.T) {
	const format = `{{.Module.Path}} {{.ImportPath}} {{join .Imports " "}} | {{join .TestImports " "}} {{join .XTestImports " "}}`
	list := exec.Command("go", "list", "-f", format, "./...")
	list.Dir = "../.."
	out, err := list.Output()
	if err != nil {
		t.Fatal("go list: ", err)
	}
	for line := range strings.Lines(string(out)) {
		code, tests, _ := strings.Cut(line, "|")
		words := strings.Fields(code)
		module, pkg := words[0], strings.TrimPrefix(words[1], words[0]+"/")
		own, other := split(module, words[2:])
		ownInTests, _ := split(module, strings.Fields(tests))
		for _, fault := range violations(pkg, append(own, ownInTests...), other) {
			t.Error(fault)
		}
	}
}
