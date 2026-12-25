// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package engine holds the rules of Hikma. It does no I/O.
package engine

import (
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/engine"
)

// DefaultStructureEngine is the StructureEngine of Hikma.
type DefaultStructureEngine struct{}

// The compiler stops here when DefaultStructureEngine does not fit its contract.
var _ engine.StructureEngine = DefaultStructureEngine{}

// Assess joins the structures and gives the state of each entry in the concern.
func (DefaultStructureEngine) Assess(structures []data.Structure, concern data.Concern) data.Assessment {
	var all layers
	for _, s := range structures {
		all = append(all, file{structure: s, concern: concern.Name})
	}
	entries, refused := all.entries()
	assessment := data.Assessment{Refused: refused}
	for _, e := range entries {
		assessment.Entries = append(assessment.Entries, data.AssessedEntry{Entry: e, State: stateOf(e, concern)})
	}
	return assessment
}
