// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package engine_test

import (
	"slices"
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/service/engine"
)

// hikma contains the entries mandatory for every concern (ADR-0019).
var hikma = data.Structure{Type: "hikma", Version: 1, Entries: []data.Entry{
	{Kind: data.File, Path: ".hikma/config", Mandatory: true},
	{Kind: data.File, Path: "{{concern}}.org", Mandatory: true},
	{Kind: data.Folder, Path: "task", Mandatory: true, About: "One file or folder per piece of work."},
}}

// software is a minimal template.
var software = data.Structure{Type: "software", Version: 1, Entries: []data.Entry{
	{Kind: data.File, Path: "readme.org", Mandatory: true},
	{Kind: data.File, Path: "product/vision.org", Template: "vision.org"},
	{Kind: data.File, Path: "business/pricing.org", NotNeeded: "Internal tool. It is not sold."},
	{Kind: data.File, Path: "delivery/release-procedure.org", Mandatory: true, NotNeeded: "It is never released."},
	{Kind: data.File, Path: "architecture/decision/adr-*.org"},
}}

// find returns the entry of the given path, and fails the test if there is none.
func find(t *testing.T, a data.Assessment, path string) data.AssessedEntry {
	t.Helper()
	i := slices.IndexFunc(a.Entries, func(e data.AssessedEntry) bool { return e.Path == path })
	if i < 0 {
		t.Fatalf("no entry %s in %v", path, a.Entries)
	}
	return a.Entries[i]
}

func TestEachEntryHasOneState(t *testing.T) {
	concern := data.Concern{Name: "demo", Paths: []string{
		".hikma", ".hikma/config", "demo.org", "architecture/decision/adr-00001-go.org", "notes.txt",
	}}
	got := engine.DefaultStructureEngine{}.Assess([]data.Structure{hikma, software}, concern)
	want := []struct {
		path, askedBy string
		state         data.State
	}{
		{".hikma/config", "hikma", data.Present},
		{"demo.org", "hikma", data.Present},
		{"task", "hikma", data.Missing},
		{"readme.org", "software", data.Missing},
		{"product/vision.org", "software", data.Optional},
		{"business/pricing.org", "software", data.NotNeeded},
		{"delivery/release-procedure.org", "software", data.NotNeeded},
		{"architecture/decision/adr-*.org", "software", data.Present},
	}
	if len(got.Entries) != len(want) || len(got.Refused) != 0 {
		t.Fatalf("got %d entries and refused %v, want %d and none", len(got.Entries), got.Refused, len(want))
	}
	for i, w := range want {
		if e := got.Entries[i]; e.Path != w.path || e.AskedBy != w.askedBy || e.State != w.state {
			t.Errorf("got %s, %s, %s, want %s, %s, %s", e.Path, e.AskedBy, e.State, w.path, w.askedBy, w.state)
		}
	}
}

func TestAConcernWithoutATypeHasTheRulesOfHikma(t *testing.T) {
	got := engine.DefaultStructureEngine{}.Assess([]data.Structure{hikma}, data.Concern{Name: "demo"})
	if len(got.Entries) != 3 || find(t, got, "demo.org").State != data.Missing {
		t.Errorf("got %v", got.Entries)
	}
}

func TestATemplateCannotLoosenARuleOfHikma(t *testing.T) {
	for name, entry := range map[string]data.Entry{
		"optional":   {Kind: data.Folder, Path: "task"},
		"not needed": {Kind: data.Folder, Path: "task", Mandatory: true, NotNeeded: "We do not want tasks."},
	} {
		t.Run(name, func(t *testing.T) {
			template := data.Structure{Type: "book", Entries: []data.Entry{entry}}
			got := engine.DefaultStructureEngine{}.Assess([]data.Structure{hikma, template}, data.Concern{Name: "demo"})
			if task := find(t, got, "task"); task.State != data.Missing || task.AskedBy != "hikma" {
				t.Errorf("got %s, asked by %s", task.State, task.AskedBy)
			}
			if !slices.Equal(got.Refused, []string{"task"}) {
				t.Errorf("refused %v", got.Refused)
			}
		})
	}
}

func TestATemplateMayAddTextsToARuleOfHikma(t *testing.T) {
	entry := data.Entry{Kind: data.Folder, Path: "task", Mandatory: true,
		About: "One folder per chapter review.", Matters: "Every book.", Template: "review.org"}
	template := data.Structure{Type: "book", Entries: []data.Entry{entry}}
	got := engine.DefaultStructureEngine{}.Assess([]data.Structure{hikma, template}, data.Concern{Name: "demo"})
	entry.AskedBy = "hikma"
	if task := find(t, got, "task").Entry; task != entry || len(got.Refused) != 0 {
		t.Errorf("got %+v, refused %v", task, got.Refused)
	}
}

func TestATemplateMayTightenAnOptionalEntry(t *testing.T) {
	base := data.Structure{Type: "hikma", Entries: []data.Entry{{Kind: data.File, Path: "licence.org"}}}
	template := data.Structure{Type: "book", Entries: []data.Entry{{Kind: data.File, Path: "licence.org", Mandatory: true}}}
	got := engine.DefaultStructureEngine{}.Assess([]data.Structure{base, template}, data.Concern{Name: "demo"})
	if e := find(t, got, "licence.org"); e.State != data.Missing || e.AskedBy != "book" {
		t.Errorf("got %s, asked by %s", e.State, e.AskedBy)
	}
}

func TestTheInputIsNotChanged(t *testing.T) {
	engine.DefaultStructureEngine{}.Assess([]data.Structure{hikma, software}, data.Concern{Name: "demo"})
	if e := hikma.Entries[1]; e.Path != "{{concern}}.org" || e.AskedBy != "" {
		t.Errorf("the rules of Hikma are changed: %v", e)
	}
}
