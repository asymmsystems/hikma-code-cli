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

// link is one link of a Chain of Responsibility. It returns a state and true when it knows the answer,
// and false when the next link has to answer.
type link func(e data.Entry, c data.Concern) (data.State, bool)

// chain holds the links in the order in which they are asked.
var chain = []link{present, notNeeded, missing}

// stateOf returns the answer of the first link that knows it.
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

// literal takes the special meaning from every character of path.Match except the star.
var literal = strings.NewReplacer("[", `\[`, "?", `\?`)

// matches says whether a path fits the path of an entry. A star does not stand for a hidden name,
// so a .gitkeep does not count as content.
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
