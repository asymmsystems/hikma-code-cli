// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package filesystem_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/service/accessor/filesystem"
)

// concernWith creates a concern in a temporary folder, along with the given structure file.
func concernWith(t *testing.T, content string) string {
	t.Helper()
	concern := t.TempDir()
	if err := os.Mkdir(filepath.Join(concern, ".hikma"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(concern, ".hikma", "structure.xml"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return concern
}

func TestStructure(t *testing.T) {
	concern := concernWith(t, `<structure type="book" version="3"><dir path="chapter" mandatory="yes"/></structure>`)
	got, found, err := filesystem.StructureAccessor{}.Structure(concern)
	if err != nil || !found || got.Type != "book" || got.Version != 3 || len(got.Entries) != 1 {
		t.Errorf("got %+v, %v, %v", got, found, err)
	}
}

func TestNoStructureFileIsNotAnError(t *testing.T) {
	if _, found, err := (filesystem.StructureAccessor{}).Structure(t.TempDir()); found || err != nil {
		t.Errorf("got %v, %v", found, err)
	}
}

func TestTheErrorContainsThePath(t *testing.T) {
	concern := concernWith(t, `<structure><dir path="a"/></structure>`)
	_, found, err := filesystem.StructureAccessor{}.Structure(concern)
	if found || err == nil || !strings.Contains(err.Error(), filepath.Join(".hikma", "structure.xml")) {
		t.Errorf("got %v, %v", found, err)
	}
}

func TestAnUnreadableStructureFileIsAnError(t *testing.T) {
	concern := t.TempDir()
	// A folder in place of the file, since file permissions do not apply to root.
	if err := os.MkdirAll(filepath.Join(concern, ".hikma", "structure.xml"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, found, err := (filesystem.StructureAccessor{}).Structure(concern); found || err == nil {
		t.Errorf("got %v, %v", found, err)
	}
}
