// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package embedded provides what is embedded in the executable.
package embedded

import (
	_ "embed"
	"strings"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/common/structurexml"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/access"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

//go:embed structure-hikma.xml
var rulesOfHikma string

// StructureAccessor provides the rules of Hikma.
type StructureAccessor struct{}

var _ access.StructureAccessor = StructureAccessor{}

// Structure returns the same rules for every concern.
func (StructureAccessor) Structure(string) (data.Structure, bool, error) {
	structure, err := structurexml.Parse(strings.NewReader(rulesOfHikma))
	return structure, err == nil, err
}
