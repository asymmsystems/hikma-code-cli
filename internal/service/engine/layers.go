// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package engine

import (
	"strings"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

// source provides the entries expected in a concern. This is the component of the Composite pattern i.e.
// a structure file is a source, and a list of sources is a source as well.
type source interface {
	// refused contains the paths of the mandatory entries which a later source tried to loosen.
	entries() (all []data.Entry, refused []string)
}

// file is the leaf i.e. a single structure file.
type file struct {
	structure data.Structure
	concern   string // replaces {{concern}} in the paths
}

func (f file) entries() (all []data.Entry, refused []string) {
	for _, e := range f.structure.Entries {
		e.Path = strings.ReplaceAll(e.Path, "{{concern}}", f.concern)
		e.AskedBy = f.structure.Type
		all = append(all, e)
	}
	return all, nil
}

// layers is the composite. Order matters, since a later source cannot loosen an earlier one.
type layers []source

func (l layers) entries() (all []data.Entry, refused []string) {
	position := map[string]int{} // index of each path in all
	for _, s := range l {
		entries, inner := s.entries()
		refused = append(refused, inner...)
		for _, e := range entries {
			i, known := position[e.Path]
			if !known {
				position[e.Path] = len(all)
				all = append(all, e)
				continue
			}
			if loosens(all[i], e) {
				refused = append(refused, e.Path)
			}
			all[i] = tighten(all[i], e)
		}
	}
	return all, refused
}

// loosens checks if the later entry loosens an entry which is already mandatory.
func loosens(earlier, later data.Entry) bool {
	return earlier.Mandatory && (!later.Mandatory || later.NotNeeded != "")
}

// tighten merges 2 entries of the same path. Texts of the later entry take precedence. However it can
// decide on the need only if the earlier entry is not mandatory.
func tighten(earlier, later data.Entry) data.Entry {
	joined := earlier
	if !earlier.Mandatory {
		joined.Mandatory, joined.NotNeeded, joined.AskedBy = later.Mandatory, later.NotNeeded, later.AskedBy
	}
	if later.About != "" {
		joined.About = later.About
	}
	if later.Matters != "" {
		joined.Matters = later.Matters
	}
	if later.Template != "" {
		joined.Template = later.Template
	}
	return joined
}
