// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package structurexml_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/common/structurexml"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

func TestParse(t *testing.T) {
	const content = `<?xml version="1.0" encoding="UTF-8"?>
<structure type="software" version="2">
  <stages><stage id="initial"/></stages>
  <dir path="knowledge" mandatory="yes" from="initial"><about>Notes, one folder
    per topic.</about></dir>
  <file id="BUS-04" path="business/pricing.org" mandatory="no" template="pricing.org" needed="no" reason="It is not sold.">
    <about>What does it cost?</about>
    <matters>Only if it is sold.</matters>
    <not-here>market</not-here>
  </file>
  <dir path="metric" mandatory="no" reason="ignored without needed"/>
</structure>`
	want := data.Structure{Type: "software", Version: 2, Entries: []data.Entry{
		{Kind: data.Folder, Path: "knowledge", Mandatory: true, About: "Notes, one folder per topic."},
		{Kind: data.File, Path: "business/pricing.org", NotNeeded: "It is not sold.", Template: "pricing.org",
			About: "What does it cost?", Matters: "Only if it is sold."},
		{Kind: data.Folder, Path: "metric"},
	}}
	got, err := structurexml.Parse(strings.NewReader(content))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v\nwant %+v", got, err, want)
	}
}

func TestParseReturnsTheFault(t *testing.T) {
	for _, c := range []struct{ name, content, want string }{
		{"not XML", `vision`, "invalid XML"},
		{"truncated", `<structure type="t" version="1"><dir path="a" mandatory="yes"/>`, "invalid XML"},
		{"another root", `<layout type="t" version="1"/>`, "invalid XML"},
		{"version is not a number", `<structure type="t" version="x"/>`, "invalid XML"},
		{"unknown element", `<structure><link path="a" mandatory="yes"/></structure>`, "unknown element <link>"},
		{"no path", `<structure><dir mandatory="yes"/></structure>`, "<dir> has no path"},
		{"mandatory is mistyped", `<structure><dir path="a" mandatory="yess"/></structure>`, `a: mandatory shall be yes or no, but it is "yess"`},
		{"mandatory is absent", `<structure><dir path="a"/></structure>`, `a: mandatory shall be yes or no, but it is ""`},
		{"needed is yes", `<structure><dir path="a" mandatory="yes" needed="yes"/></structure>`, "a: needed shall be no"},
		{"no reason", `<structure><dir path="a" mandatory="yes" needed="no" reason=" "/></structure>`, `a: needed="no" shall have a reason`},
		{"later stage", `<structure><stages><stage id="x"/><stage id="y"/></stages><dir path="a" mandatory="yes" from="y"/></structure>`, `a: stage "y" is not supported yet`},
		{"stage without stages", `<structure><dir path="a" mandatory="yes" from="y"/></structure>`, `a: stage "y" is not supported yet`},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := structurexml.Parse(strings.NewReader(c.content))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got error %v, want %q", err, c.want)
			}
			if !reflect.DeepEqual(got, data.Structure{}) {
				t.Errorf("got %+v along with the error", got)
			}
		})
	}
}
