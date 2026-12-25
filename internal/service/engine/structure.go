// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package engine contains the business rules. Engines are pure, hence shall not do any I/O (ADR-0021).
package engine

import (
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/engine"
)

// DefaultStructureEngine is the default implementation of StructureEngine.
type DefaultStructureEngine struct{}

// Compile time check, since Go has no implements keyword.
var _ engine.StructureEngine = DefaultStructureEngine{}

// Assess merges the structures and determines the state of each entry.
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
