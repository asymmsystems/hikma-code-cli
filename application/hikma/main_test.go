// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/wiring"
)

// fixed is a ValidateManager which returns the same report always.
type fixed struct {
	report data.Report
	err    error
}

func (f fixed) Validate(string) (data.Report, error) { return f.report, f.err }

func execute(m fixed, args ...string) (status int, out, errOut string) {
	var o, e bytes.Buffer
	status = run(args, wiring.Assembly{Validate: m}, &o, &e)
	return status, o.String(), e.String()
}

var sample = fixed{report: data.Report{
	Concern:    "demo",
	Structures: []data.Structure{{Type: "hikma", Version: 1}, {Type: "software", Version: 4}},
	Assessment: data.Assessment{
		Refused: []string{"task"},
		Entries: []data.AssessedEntry{
			{Entry: data.Entry{Kind: data.File, Path: "demo.org", AskedBy: "hikma"}, State: data.Present},
			{Entry: data.Entry{Kind: data.Folder, Path: "task", About: "Work.", AskedBy: "hikma"}, State: data.Missing},
			{Entry: data.Entry{Kind: data.File, Path: "product/vision.org", Template: "vision.org", About: "Why?",
				Matters: "Every product.", AskedBy: "software"}, State: data.Optional},
			{Entry: data.Entry{Kind: data.File, Path: "product/roadmap.org", Template: "roadmap.org", AskedBy: "software"}, State: data.Optional},
			{Entry: data.Entry{Kind: data.File, Path: "metric/*.xml", AskedBy: "software"}, State: data.Optional},
			{Entry: data.Entry{Kind: data.File, Path: "makefile", AskedBy: "software"}, State: data.Optional},
			{Entry: data.Entry{Kind: data.Folder, Path: "repository/env", AskedBy: "software"}, State: data.Optional},
			{Entry: data.Entry{Kind: data.File, Path: "business/pricing.org", NotNeeded: "It is not sold."}, State: data.NotNeeded},
		},
	},
}}

func TestValidatePrintsTheReport(t *testing.T) {
	const want = `Concern demo
  Rules of hikma, version 1
  Rules of software, version 4
  task is mandatory for every concern. The structure file cannot loosen it.

Missing, mandatory (1)
  task                                     Work. (hikma)

Optional, not written (4)
  product         2  vision, roadmap
  metric          1  *.xml
  .               1  makefile

Not needed (1)
  business/pricing.org                     It is not sold.

Result: 1 present, 1 missing
`
	status, out, errOut := execute(sample, "validate")
	if status != success || out != want || errOut != "" {
		t.Errorf("status %d, error %q, got\n%s\nwant\n%s", status, errOut, out, want)
	}
}

func TestValidateAllPrintsTheQuestions(t *testing.T) {
	_, out, _ := execute(sample, "validate", "--all")
	const want = `
  product/vision.org                       Why? (software)
                                           Every product.
`
	if !strings.Contains(out, want) {
		t.Errorf("got\n%s", out)
	}
}

func TestStrictChangesOnlyTheStatus(t *testing.T) {
	_, report, _ := execute(sample, "validate")
	if status, out, _ := execute(sample, "validate", "--strict"); status != gap || out != report {
		t.Errorf("status %d, got\n%s", status, out)
	}
	complete := fixed{report: data.Report{Structures: sample.report.Structures}}
	if status, _, _ := execute(complete, "validate", "--strict"); status != success {
		t.Errorf("status %d although nothing is missing", status)
	}
}

func TestFailures(t *testing.T) {
	for _, c := range []struct {
		name string
		m    fixed
		args []string
		want string
	}{
		{"no command", sample, nil, "usage: hikma"},
		{"unknown command", sample, []string{"valdate"}, `unknown command "valdate"`},
		{"unknown flag", sample, []string{"validate", "--strct"}, "-strct"},
		{"unexpected argument", sample, []string{"validate", "demo"}, `unexpected argument "demo"`},
		{"invalid structure file", fixed{err: errors.New("no reason")}, []string{"validate", "--strict"}, "hikma validate: no reason"},
	} {
		t.Run(c.name, func(t *testing.T) {
			status, out, errOut := execute(c.m, c.args...)
			if status != failure || out != "" || !strings.Contains(errOut, c.want) {
				t.Errorf("status %d, out %q, error %q", status, out, errOut)
			}
		})
	}
}

func TestLongSummaryIsWrapped(t *testing.T) {
	var out bytes.Buffer
	var entries []data.Entry
	for range 40 {
		entries = append(entries, data.Entry{Kind: data.File, Path: "product/vision.org", Template: "vision.org"})
	}
	printSummary(&out, entries)
	if got := strings.Count(out.String(), "vision"); got != 40 {
		t.Errorf("got %d names", got)
	}
	for line := range strings.Lines(out.String()) {
		if len(strings.TrimRight(line, "\n")) > lineWidth {
			t.Errorf("line of %d characters: %s", len(line), line)
		}
	}
}

// TestStandardAssembly runs the command on a real concern, without any fake.
func TestStandardAssembly(t *testing.T) {
	t.Chdir(t.TempDir())
	if out, err := exec.Command("git", "init", "--quiet").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if err := os.MkdirAll(".hikma", 0o755); err != nil {
		t.Fatal(err)
	}
	const structure = `<structure type="book" version="1"><file path="outline.org" mandatory="yes"/></structure>`
	if err := os.WriteFile(".hikma/structure.xml", []byte(structure), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	status := run([]string{"validate", "--strict"}, wiring.Standard(), &out, &errOut)
	if status != gap || !strings.Contains(out.String(), "Missing, mandatory (4)") || errOut.Len() > 0 {
		t.Errorf("status %d, error %q, got\n%s", status, errOut.String(), out.String())
	}
}
