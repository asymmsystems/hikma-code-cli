// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package access contains the accessor contracts. A contract is named after what is consumed, and not
// after the location or the format of it.
package access

import "github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"

// StructureAccessor provides a structure file, irrespective of where it is located.
type StructureAccessor interface {
	// Structure takes the path of the concern. It returns false if there is no structure file, since that
	// is not an error (ADR-0019).
	Structure(concern string) (data.Structure, bool, error)
}
