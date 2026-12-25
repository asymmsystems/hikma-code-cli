// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package engine

import (
	"reflect"
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

// A composite can contain another composite. Therefore 3 levels shall give the same result, flat or nested.
func TestLayersInLayers(t *testing.T) {
	of := func(name string, entries ...data.Entry) source {
		return file{structure: data.Structure{Type: name, Entries: entries}, concern: "demo"}
	}
	hikma := of("hikma", data.Entry{Path: "task", Mandatory: true})
	asymm := of("asymm", data.Entry{Path: "readme.org", Mandatory: true})
	book := of("book", data.Entry{Path: "readme.org"}, data.Entry{Path: "outline.org", Mandatory: true})

	flat, flatRefused := layers{hikma, asymm, book}.entries()
	nested, nestedRefused := layers{hikma, layers{asymm, book}}.entries()

	if !reflect.DeepEqual(flat, nested) || len(flat) != 3 {
		t.Errorf("flat %v, nested %v", flat, nested)
	}
	if want := []string{"readme.org"}; !reflect.DeepEqual(flatRefused, want) || !reflect.DeepEqual(nestedRefused, want) {
		t.Errorf("refused flat %v, nested %v", flatRefused, nestedRefused)
	}
}

func TestMatches(t *testing.T) {
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"task", "task", true},
		{"task", "task/task-00001.org", false},
		{"architecture/decision/adr-*.org", "architecture/decision/adr-00001-go.org", true},
		{"architecture/decision/adr-*.org", "architecture/decision/old/adr-00001-go.org", false},
		{"repository/code/*", "repository/code/hikma-code-cli", true},
		{"repository/code/*", "repository/code/.gitkeep", false},
		{".hikma/config", ".hikma/config", true},
		{"note[1].org", "note[1].org", true},
		{"note[1].org", "note1.org", false},
		{"what?.org", "whats.org", false},
	} {
		if got := matches(c.pattern, c.path); got != c.want {
			t.Errorf("%s matches %s: got %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}
