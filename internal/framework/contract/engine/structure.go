// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package engine holds the contracts of the engines. An engine holds rules and does no I/O.
package engine

import "github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"

// StructureEngine knows the rules of what a concern must have.
type StructureEngine interface {
	// Assess joins the structures and gives the state of each entry in the concern.
	// An earlier structure is the stronger one: a later one adds to it and cannot loosen it.
	Assess(structures []data.Structure, concern data.Concern) data.Assessment
}
