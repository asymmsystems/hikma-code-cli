// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package manager_test

import (
	"errors"
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/access"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
	"github.com/asymmsystems/hikma-code-cli/internal/service/manager"
)

// Fakes of the contracts. No mocking framework is required, since each contract has a single method.
type (
	level   struct{ name string }
	concern struct{ err error }
	engine  struct{}
)

var errBroken = errors.New("broken")

func (l level) Structure(string) (data.Structure, bool, error) {
	switch l.name {
	case "none":
		return data.Structure{}, false, nil
	case "broken":
		return data.Structure{}, false, errBroken
	}
	return data.Structure{Type: l.name}, true, nil
}

func (c concern) Concern(path string) (data.Concern, error) { return data.Concern{Name: path}, c.err }

// Assess returns the levels it has received as refused, in order to verify the delegation.
func (engine) Assess(structures []data.Structure, c data.Concern) data.Assessment {
	refused := []string{c.Name}
	for _, s := range structures {
		refused = append(refused, s.Type)
	}
	return data.Assessment{Refused: refused}
}

func TestValidate(t *testing.T) {
	for _, c := range []struct {
		name    string
		levels  []access.StructureAccessor
		concern concern
		want    []string
		err     error
	}{
		{"levels are in order", []access.StructureAccessor{level{"hikma"}, level{"book"}}, concern{}, []string{"demo", "hikma", "book"}, nil},
		{"a level can be absent", []access.StructureAccessor{level{"hikma"}, level{"none"}}, concern{}, []string{"demo", "hikma"}, nil},
		{"a broken level", []access.StructureAccessor{level{"hikma"}, level{"broken"}}, concern{}, nil, errBroken},
		{"a broken concern", nil, concern{errBroken}, nil, errBroken},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := manager.DefaultValidateManager{Levels: c.levels, Concern: c.concern, Engine: engine{}}.Validate("demo")
			if !errors.Is(err, c.err) || len(got.Refused) != len(c.want) {
				t.Fatalf("got %v, %v, want %v, %v", got.Refused, err, c.want, c.err)
			}
			for i, w := range c.want {
				if got.Refused[i] != w {
					t.Errorf("got %v, want %v", got.Refused, c.want)
				}
			}
		})
	}
}
