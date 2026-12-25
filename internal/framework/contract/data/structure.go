// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package data holds the data that the layers pass to each other. It has no behaviour.
package data

// Kind says whether an entry is a folder or a file.
type Kind string

// The kinds of an entry, by their names in a structure file.
const (
	Folder Kind = "dir"
	File   Kind = "file"
)

// Entry is one folder or file that a concern is expected to have.
type Entry struct {
	Kind      Kind
	Path      string // relative to the concern. A star stands for a name or a part of it
	Mandatory bool
	NotNeeded string // the reason why the owner does not need the entry, or empty
	About     string // the question that the entry answers
	Matters   string // when the entry matters
	Template  string // the item template, when the entry is a document
	AskedBy   string // the type of the structure that asks for the entry
}

// Structure is the content of one structure file.
type Structure struct {
	Type    string
	Version int
	Entries []Entry
}

// Concern is what the rules know about a concern.
type Concern struct {
	Name  string
	Paths []string // every folder and file that exists, relative to the concern
}

// State is what the report says about an entry.
type State string

// The states of an entry.
const (
	Present   State = "present"
	NotNeeded State = "not needed"
	Missing   State = "missing"
	Optional  State = "optional, not written"
)

// AssessedEntry is an entry with its state.
type AssessedEntry struct {
	Entry
	State State
}

// Assessment is the result of comparing a concern with what it is expected to have.
type Assessment struct {
	Entries []AssessedEntry
	Refused []string // the mandatory paths that a later structure tried to loosen
}
