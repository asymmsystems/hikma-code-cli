// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package engine

import (
	"path"
	"slices"
	"strings"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

// link is a handler of the Chain of Responsibility pattern. It returns false if it cannot determine the
// state, in order to delegate to the next link.
type link func(e data.Entry, c data.Concern) (data.State, bool)

// chain defines the precedence of the states.
var chain = []link{present, notNeeded, missing}

// stateOf returns the state determined by the first link that can. Otherwise the entry is optional.
func stateOf(e data.Entry, c data.Concern) data.State {
	for _, ask := range chain {
		if state, known := ask(e, c); known {
			return state
		}
	}
	return data.Optional
}

func present(e data.Entry, c data.Concern) (data.State, bool) {
	exists := slices.ContainsFunc(c.Paths, func(p string) bool { return matches(e.Path, p) })
	return data.Present, exists
}

func notNeeded(e data.Entry, _ data.Concern) (data.State, bool) {
	return data.NotNeeded, e.NotNeeded != ""
}

func missing(e data.Entry, _ data.Concern) (data.State, bool) {
	return data.Missing, e.Mandatory
}

// literal escapes the special characters of path.Match, since only the star is a wildcard in a structure file.
var literal = strings.NewReplacer("[", `\[`, "?", `\?`)

// matches checks if a path matches the path of an entry. A star does not match hidden names, hence a folder
// with only a .gitkeep is considered empty.
func matches(pattern, p string) bool {
	patterns, names := strings.Split(pattern, "/"), strings.Split(p, "/")
	if len(patterns) != len(names) {
		return false
	}
	for i, name := range names {
		if strings.HasPrefix(name, ".") && !strings.HasPrefix(patterns[i], ".") {
			return false
		}
		if fits, err := path.Match(literal.Replace(patterns[i]), name); err != nil || !fits {
			return false
		}
	}
	return true
}
