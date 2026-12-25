// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package wiring decides which implementations are used by an application.
package wiring

import (
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/access"
	contract "github.com/asymmsystems/hikma-code-cli/internal/framework/contract/manager"
	"github.com/asymmsystems/hikma-code-cli/internal/service/accessor/embedded"
	"github.com/asymmsystems/hikma-code-cli/internal/service/accessor/filesystem"
	"github.com/asymmsystems/hikma-code-cli/internal/service/accessor/git"
	"github.com/asymmsystems/hikma-code-cli/internal/service/engine"
	"github.com/asymmsystems/hikma-code-cli/internal/service/manager"
)

// Assembly contains the managers available to an application.
type Assembly struct {
	Validate contract.ValidateManager
}

// Standard is the assembly of the Hikma CLI.
func Standard() Assembly {
	return Assembly{
		Validate: manager.DefaultValidateManager{
			// Rules of Hikma take precedence over the structure file of the concern (ADR-0019).
			Levels:  []access.StructureAccessor{embedded.StructureAccessor{}, filesystem.StructureAccessor{}},
			Concern: git.ConcernAccessor{},
			Engine:  engine.DefaultStructureEngine{},
		},
	}
}
