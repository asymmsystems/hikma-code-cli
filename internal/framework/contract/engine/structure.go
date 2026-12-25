// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package engine contains the engine contracts. Engines are pure, hence shall not do any I/O (ADR-0021).
package engine

import "github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"

// StructureEngine determines what a concern must have, and what is missing in it.
type StructureEngine interface {
	// Assess merges the structures in the given order and determines the state of each entry.
	// A later structure may add entries, however it cannot loosen what is already mandatory (ADR-0019).
	Assess(structures []data.Structure, concern data.Concern) data.Assessment
}
