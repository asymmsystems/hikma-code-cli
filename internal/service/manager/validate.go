// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package manager contains the use cases. A manager only orchestrates, hence contains no rules and no I/O.
package manager

import (
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/access"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/engine"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/manager"
)

// DefaultValidateManager is the default implementation of ValidateManager.
type DefaultValidateManager struct {
	Levels  []access.StructureAccessor // in the order of precedence
	Concern access.ConcernAccessor
	Engine  engine.StructureEngine
}

var _ manager.ValidateManager = DefaultValidateManager{}

// Validate collects the structure of each level and the facts of the concern, and delegates to the engine.
func (m DefaultValidateManager) Validate(path string) (data.Report, error) {
	concern, err := m.Concern.Concern(path)
	if err != nil {
		return data.Report{}, err
	}
	report := data.Report{Concern: concern.Name}
	for _, level := range m.Levels {
		structure, found, err := level.Structure(path)
		if err != nil {
			return data.Report{}, err
		}
		if found {
			report.Structures = append(report.Structures, structure)
		}
	}
	report.Assessment = m.Engine.Assess(report.Structures, concern)
	return report, nil
}
