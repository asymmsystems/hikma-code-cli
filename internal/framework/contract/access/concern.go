// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package access

import "github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"

// ConcernAccessor provides the facts of a concern.
type ConcernAccessor interface {
	// Concern takes the path of the concern.
	Concern(path string) (data.Concern, error)
}
