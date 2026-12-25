// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package engine

import (
	"strings"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

// source gives the entries that a concern is expected to have. It is the component of a Composite:
// one structure file is a source, and several sources together are a source too.
type source interface {
	// entries also returns the mandatory paths that a later source tried to loosen.
	entries() (all []data.Entry, refused []string)
}

// file is the leaf: the entries of one structure file.
type file struct {
	structure data.Structure
	concern   string // the name that takes the place of {{concern}}
}

func (f file) entries() (all []data.Entry, refused []string) {
	for _, e := range f.structure.Entries {
		e.Path = strings.ReplaceAll(e.Path, "{{concern}}", f.concern)
		e.AskedBy = f.structure.Type
		all = append(all, e)
	}
	return all, nil
}

// layers is the composite. An earlier source is the stronger one.
type layers []source

func (l layers) entries() (all []data.Entry, refused []string) {
	position := map[string]int{} // where the entry of a path stands in all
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

// loosens says whether the later entry asks for less than the mandatory entry before it.
func loosens(earlier, later data.Entry) bool {
	return earlier.Mandatory && (!later.Mandatory || later.NotNeeded != "")
}

// tighten joins 2 entries of one path. The later one gives its texts. It decides about the need only
// when the earlier one is not mandatory.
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
