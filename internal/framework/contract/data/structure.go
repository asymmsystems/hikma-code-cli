// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package data contains the data contracts shared by all the layers. Data contracts have no behavior.
package data

// Kind is the type of an entry i.e. a folder or a file.
type Kind string

// Values are the element names of the structure file.
const (
	Folder Kind = "dir"
	File   Kind = "file"
)

// Entry is a folder or a file expected in a concern.
type Entry struct {
	Kind      Kind
	Path      string // relative to the concern, star is a wildcard within a name
	Mandatory bool
	NotNeeded string // reason for not needing the entry, empty if it is needed
	About     string // question answered by the entry
	Matters   string // when the entry is relevant
	Template  string // item template, only if the entry is a document
	AskedBy   string // type of the structure which asks for the entry
}

// Structure is the content of a structure file, as per ADR-0008.
type Structure struct {
	Type    string
	Version int
	Entries []Entry
}

// Concern contains the facts of a concern which the rules depend on.
type Concern struct {
	Name  string
	Paths []string // all existing folders and files, relative to the concern
}

// State is the state of an entry, as per ADR-0011.
type State string

// TODO: "comes later" to be added along with the stages (ADR-0010).
const (
	Present   State = "present"
	NotNeeded State = "not needed"
	Missing   State = "missing"
	Optional  State = "optional, not written"
)

// AssessedEntry is an entry along with its state.
type AssessedEntry struct {
	Entry
	State State
}

// Assessment is the outcome of assessing a concern against the expected entries.
type Assessment struct {
	Entries []AssessedEntry
	Refused []string // paths of the mandatory entries which a later structure tried to loosen
}
