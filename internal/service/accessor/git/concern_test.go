// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

package git_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/asymmsystems/hikma-code-cli/internal/service/accessor/git"
)

// repository creates a git repository with the given files, isolated from the git configuration of the user.
func repository(t *testing.T, files ...string) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	root := filepath.Join(t.TempDir(), "demo")
	for _, file := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, file), []byte("ignored/\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run(t, root, "init", "--quiet")
	return root
}

func run(t *testing.T, root string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestConcern(t *testing.T) {
	root := repository(t, ".gitignore", "readme.org", "product/vision of ගුරු.org", "task/a/b.org", "ignored/x.org", "deleted.org")
	run(t, root, "add", "readme.org", "deleted.org")
	if err := os.Remove(filepath.Join(root, "deleted.org")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := git.ConcernAccessor{}.Concern(root)
	if err != nil || got.Name != "demo" {
		t.Fatalf("got %+v, %v", got, err)
	}
	slices.Sort(got.Paths)
	want := []string{".gitignore", "product", "product/vision of ගුරු.org", "readme.org", "task", "task/a", "task/a/b.org"}
	if !slices.Equal(got.Paths, want) {
		t.Errorf("got  %q\nwant %q", got.Paths, want)
	}
}

func TestAConcernCanBeAFolderOfARepository(t *testing.T) {
	root := repository(t, "readme.org", "project/hikma/readme.org")
	got, err := git.ConcernAccessor{}.Concern(filepath.Join(root, "project", "hikma"))
	if err != nil || got.Name != "hikma" || !slices.Equal(got.Paths, []string{"readme.org"}) {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestNewRepositoryHasNoPaths(t *testing.T) {
	root := repository(t, "x")
	if err := os.Remove(filepath.Join(root, "x")); err != nil {
		t.Fatal(err)
	}
	if got, err := (git.ConcernAccessor{}).Concern(root); err != nil || len(got.Paths) != 0 {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestTheErrorIsTheMessageOfGit(t *testing.T) {
	t.Setenv("GIT_CEILING_DIRECTORIES", os.TempDir())
	_, err := git.ConcernAccessor{}.Concern(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("got %v", err)
	}
}
