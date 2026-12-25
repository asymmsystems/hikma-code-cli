// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package structurexml parses the XML format of a structure file (ADR-0008).
package structurexml

import (
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

type document struct {
	XMLName xml.Name `xml:"structure"`
	Type    string   `xml:"type,attr"`
	Version int      `xml:"version,attr"`
	Stages  []stage  `xml:"stages>stage"`
	Entries []entry  `xml:",any"` // dir and file, in the order of the document
}

type stage struct {
	ID string `xml:"id,attr"`
}

type entry struct {
	XMLName   xml.Name
	Path      string `xml:"path,attr"`
	Mandatory string `xml:"mandatory,attr"`
	From      string `xml:"from,attr"`
	Needed    string `xml:"needed,attr"`
	Reason    string `xml:"reason,attr"`
	Template  string `xml:"template,attr"`
	About     string `xml:"about"`
	Matters   string `xml:"matters"`
}

// Parse returns the structure, or the first fault found.
//
// TODO: validation against the schema is yet to be added (ADR-0009). Therefore unknown elements within an
// entry and unknown attributes are ignored for now.
func Parse(r io.Reader) (data.Structure, error) {
	var doc document
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return data.Structure{}, fmt.Errorf("invalid XML: %w", err)
	}
	structure := data.Structure{Type: doc.Type, Version: doc.Version}
	for _, e := range doc.Entries {
		if err := e.validate(doc.Stages); err != nil {
			return data.Structure{}, err
		}
		structure.Entries = append(structure.Entries, e.toData())
	}
	return structure, nil
}

func (e entry) toData() data.Entry {
	entry := data.Entry{
		Kind:      data.Kind(e.XMLName.Local),
		Path:      e.Path,
		Mandatory: e.Mandatory == "yes",
		About:     oneLine(e.About),
		Matters:   oneLine(e.Matters),
		Template:  e.Template,
	}
	if e.Needed == "no" {
		entry.NotNeeded = oneLine(e.Reason)
	}
	return entry
}

func (e entry) validate(stages []stage) error {
	switch kind := data.Kind(e.XMLName.Local); {
	case kind != data.Folder && kind != data.File:
		return fmt.Errorf("unknown element <%s>", kind)
	case e.Path == "":
		return fmt.Errorf("<%s> has no path", kind)
	case e.Mandatory != "yes" && e.Mandatory != "no":
		return fmt.Errorf("%s: mandatory shall be yes or no, but it is %q", e.Path, e.Mandatory)
	case e.Needed != "" && e.Needed != "no":
		return fmt.Errorf("%s: needed shall be no if it is given, but it is %q", e.Path, e.Needed)
	case e.Needed == "no" && strings.TrimSpace(e.Reason) == "":
		return fmt.Errorf("%s: needed=\"no\" shall have a reason", e.Path)
	case e.From != "" && (len(stages) == 0 || e.From != stages[0].ID):
		// Ignoring it would report the entry as missing before its stage.
		return fmt.Errorf("%s: stage %q is not supported yet", e.Path, e.From)
	}
	return nil
}

// oneLine removes the line breaks and the indentation of the XML from a text.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}
