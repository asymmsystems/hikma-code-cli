// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package filesystem provides what is located in the folder of a concern.
package filesystem

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/common/structurexml"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/access"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

// StructureAccessor provides the structure file owned by a concern.
type StructureAccessor struct{}

var _ access.StructureAccessor = StructureAccessor{}

// Structure reads .hikma/structure.xml of the concern.
func (StructureAccessor) Structure(concern string) (data.Structure, bool, error) {
	path := filepath.Join(concern, ".hikma", "structure.xml")
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return data.Structure{}, false, nil
	}
	if err != nil {
		return data.Structure{}, false, err
	}
	defer file.Close()

	structure, err := structurexml.Parse(file)
	if err != nil {
		return data.Structure{}, false, fmt.Errorf("%s: %w", path, err)
	}
	return structure, true, nil
}
