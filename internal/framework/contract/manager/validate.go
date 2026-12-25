// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package manager contains the manager contracts. A manager orchestrates a use case.
package manager

import "github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"

// ValidateManager compares a concern with what it is expected to have.
type ValidateManager interface {
	// Validate takes the path of the concern. An entry which is missing is not an error (ADR-0011).
	Validate(concern string) (data.Report, error)
}
