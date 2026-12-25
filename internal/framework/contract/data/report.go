// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package data

// Report is the outcome of validating a concern.
type Report struct {
	Concern    string
	Structures []Structure // in the order of precedence, starting with the rules of Hikma
	Assessment
}
