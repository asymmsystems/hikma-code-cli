// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package main

import (
	"flag"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/manager"
)

// lineWidth is the maximum width of a line in the summary of optional entries.
const lineWidth = 110

func validate(args []string, m manager.ValidateManager, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("hikma validate", flag.ContinueOnError)
	flags.SetOutput(errOut)
	strict := flags.Bool("strict", false, "end with status 1 if a mandatory entry is missing")
	all := flags.Bool("all", false, "print each optional entry along with its question")
	if err := flags.Parse(args); err != nil {
		return failure
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(errOut, "hikma validate: unexpected argument %q\n", flags.Arg(0))
		return failure
	}
	report, err := m.Validate(".")
	if err != nil {
		fmt.Fprintln(errOut, "hikma validate:", err)
		return failure
	}
	printReport(out, report, *all)
	if *strict && len(in(report, data.Missing)) > 0 {
		return gap
	}
	return success
}

func printReport(out io.Writer, r data.Report, all bool) {
	printHeader(out, r)

	missing := in(r, data.Missing)
	fmt.Fprintf(out, "\nMissing, mandatory (%d)\n", len(missing))
	printEntries(out, missing)

	// An optional folder is not reported, since it is created along with its first file (ADR-0011).
	var optional []data.Entry
	for _, e := range in(r, data.Optional) {
		if e.Kind == data.File {
			optional = append(optional, e)
		}
	}
	fmt.Fprintf(out, "\nOptional, not written (%d)\n", len(optional))
	if all {
		printEntries(out, optional)
	} else {
		printSummary(out, optional)
	}

	notNeeded := in(r, data.NotNeeded)
	fmt.Fprintf(out, "\nNot needed (%d)\n", len(notNeeded))
	for _, e := range notNeeded {
		fmt.Fprintf(out, "  %-40s %s\n", e.Path, e.NotNeeded)
	}

	fmt.Fprintf(out, "\nResult: %d present, %d missing\n", len(in(r, data.Present)), len(missing))
}

// in returns the entries in the given state.
func in(r data.Report, state data.State) []data.Entry {
	var entries []data.Entry
	for _, e := range r.Entries {
		if e.State == state {
			entries = append(entries, e.Entry)
		}
	}
	return entries
}

func printHeader(out io.Writer, r data.Report) {
	fmt.Fprintf(out, "Concern %s\n", r.Concern)
	for _, s := range r.Structures {
		fmt.Fprintf(out, "  Rules of %s, version %d\n", s.Type, s.Version)
	}
	if len(r.Structures) == 1 {
		fmt.Fprintln(out, "  The concern has no type yet, hence only the rules of Hikma apply.")
	}
	for _, p := range r.Refused {
		fmt.Fprintf(out, "  %s is mandatory for every concern. The structure file cannot loosen it.\n", p)
	}
}

func printEntries(out io.Writer, entries []data.Entry) {
	for _, e := range entries {
		fmt.Fprintf(out, "  %-40s %s (%s)\n", e.Path, e.About, e.AskedBy)
		if e.Matters != "" {
			fmt.Fprintf(out, "  %-40s %s\n", "", e.Matters)
		}
	}
}

// printSummary prints the entries grouped by the top level folder.
func printSummary(out io.Writer, entries []data.Entry) {
	var folders []string
	names := map[string][]string{}
	for _, e := range entries {
		folder, rest, nested := strings.Cut(e.Path, "/")
		if !nested {
			folder, rest = ".", e.Path
		}
		if _, known := names[folder]; !known {
			folders = append(folders, folder)
		}
		if e.Template != "" {
			rest = strings.TrimSuffix(rest, path.Ext(rest)) // the item type (ADR-0014)
		}
		names[folder] = append(names[folder], rest)
	}
	for _, folder := range folders {
		head := fmt.Sprintf("  %-14s %2d  ", folder, len(names[folder]))
		line := head
		for i, name := range names[folder] {
			if i < len(names[folder])-1 {
				name += ","
			}
			if len(line)+len(name) > lineWidth {
				fmt.Fprintln(out, strings.TrimRight(line, " "))
				line = strings.Repeat(" ", len(head))
			}
			line += name + " "
		}
		fmt.Fprintln(out, strings.TrimRight(line, " "))
	}
}
