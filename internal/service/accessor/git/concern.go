// Copyright (c) 2026 Asymm (Pvt) Ltd ([asymm} systems)
// SPDX-License-Identifier: MIT
//
// @author Fahim Farook <fahim@asymm.systems>

// Package git provides what is known to git.
package git

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/access"
	"github.com/asymmsystems/hikma-code-cli/internal/framework/contract/data"
)

// ConcernAccessor provides the facts of a concern which is in a git repository.
type ConcernAccessor struct{}

var _ access.ConcernAccessor = ConcernAccessor{}

// Concern lists the tracked files, and the untracked files which are not ignored. Therefore 2 clones with
// the same files give the same result (ADR-0011). An empty folder is not listed, since git does not keep it.
func (ConcernAccessor) Concern(dir string) (data.Concern, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return data.Concern{}, err
	}
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return data.Concern{}, explain(err)
	}
	concern := data.Concern{Name: filepath.Base(root)}
	known := map[string]bool{}
	for file := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		// A deleted file is listed until the deletion is staged.
		if _, err := os.Lstat(filepath.Join(root, file)); file == "" || err != nil {
			continue
		}
		for p := file; p != "." && !known[p]; p = path.Dir(p) {
			known[p] = true
			concern.Paths = append(concern.Paths, p)
		}
	}
	return concern, nil
}

// explain replaces the exit status with the first line of the message of git, if there is any.
func explain(err error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) && len(exit.Stderr) > 0 {
		message, _, _ := strings.Cut(string(exit.Stderr), "\n")
		return fmt.Errorf("git: %s", message)
	}
	return err
}
