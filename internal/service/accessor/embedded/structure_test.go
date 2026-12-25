// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package embedded_test

import (
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/service/accessor/embedded"
)

func TestTheRulesOfHikma(t *testing.T) {
	got, found, err := embedded.StructureAccessor{}.Structure("any")
	if err != nil || !found || got.Type != "hikma" {
		t.Fatalf("got %+v, %v, %v", got, found, err)
	}
	want := map[string]data.Kind{".hikma/config": data.File, "{{concern}}.org": data.File, "task": data.Folder}
	if len(got.Entries) != len(want) {
		t.Errorf("got %d entries, want %d", len(got.Entries), len(want))
	}
	for _, e := range got.Entries {
		if !e.Mandatory || e.Kind != want[e.Path] || e.About == "" {
			t.Errorf("got %+v", e)
		}
	}
}
