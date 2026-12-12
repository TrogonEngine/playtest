// Package playtest runs game-defined scenarios and records reproducible
// evidence. It does not require a window, a renderer or an engine runtime.
package playtest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func validName(s string) bool {
	return s != "" && !strings.ContainsRune(s, 0) && s != "." && s != ".." && !strings.ContainsAny(s, "/\\") && filepath.IsLocal(s)
}

// Files returns scenario stems in lexical order, excluding links.
func Files(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.New("cannot open scenario directory")
	}
	var out []string
	for _, f := range entries {
		name, ok := strings.CutSuffix(f.Name(), ".json")
		if ok && f.Type().IsRegular() && validName(name) {
			out = append(out, name)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no scenarios in directory")
	}
	// Directory entries are sorted by full filename. The .json suffix
	// otherwise moves names like door after door-2.
	slices.Sort(out)
	return out, nil
}

// Suite binds a game to a corpus of JSON scenarios. Parse must validate
// the full input, including any game-specific limits. Simulate runs a fresh
// session and fills the result's measured fields. Its returned error becomes
// the failure message in the report, so keep private data out of that error.
//
// CheckFault, if supplied, runs after a successful baseline. Its Fault
// should have status Detected, Failed or Skipped. Both callbacks
// receive the same parsed scenario. Treat it as read-only and apply mutations
// to a disposable copy.
type Suite[S any] struct {
	Parse      func(io.Reader) (S, error)
	Simulate   func(context.Context, S, *Case) error
	CheckFault func(context.Context, S) Fault
}

// Run reports scenarios in the requested order, including duplicates.
// Names are file stems relative to dir. Files larger than 1 MiB and links
// are rejected. Parse and simulation errors are per-case failures, while
// invalid requests, inaccessible directories and cancellation stop the run.
// The reporter receives a nil fault when mutation checks are disabled.
func (s Suite[S]) Run(ctx context.Context, dir string, names []string, report func(Case, *Fault)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if report == nil || len(names) == 0 {
		return errors.New("missing scenario list or reporter")
	}
	if s.Parse == nil || s.Simulate == nil {
		return errors.New("missing scenario parser or simulation")
	}
	for _, name := range names {
		if !validName(name) {
			return errors.New("invalid scenario name")
		}
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return errors.New("cannot open scenario directory")
	}
	defer root.Close()
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		c := Case{Name: name}
		sc, err := s.readScenario(root, &c)
		if err == nil && ctx.Err() == nil {
			err = s.Simulate(ctx, sc, &c)
		}
		if err != nil {
			c.Failure = err.Error()
			if c.Failure == "" {
				c.Failure = "simulation failed"
			}
		}
		var f *Fault
		if s.CheckFault != nil && ctx.Err() == nil {
			if c.Failure != "" {
				f = &Fault{Status: Skipped, Detail: "baseline failed"}
			} else {
				fault := s.CheckFault(ctx, sc)
				switch fault.Status {
				case Detected, Failed, Skipped:
				default:
					fault.Status, fault.Detail = Failed, "invalid fault status"
				}
				f = &fault
			}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		report(c, f)
	}
	return ctx.Err()
}

func (s Suite[S]) readScenario(dir *os.Root, c *Case) (S, error) {
	var zero S
	path := c.Name + ".json"
	info, err := dir.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return zero, errors.New("scenario file unavailable")
	}
	f, err := dir.Open(path)
	if err != nil {
		return zero, errors.New("cannot open scenario")
	}
	const maxBytes = 1 << 20
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if closeErr := f.Close(); closeErr != nil {
		return zero, errors.New("cannot close scenario")
	}
	if err != nil || len(data) > maxBytes {
		return zero, errors.New("invalid scenario file")
	}
	sc, err := s.Parse(bytes.NewReader(data))
	if err != nil {
		// A parser may quote sensitive or arbitrarily long input in errors.
		return zero, errors.New("invalid scenario file")
	}
	c.ScenarioHash = fmt.Sprintf("%x", sha256.Sum256(data))
	return sc, nil
}
