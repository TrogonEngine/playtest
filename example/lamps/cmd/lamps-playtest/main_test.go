package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/trogonengine/playtest"
	"github.com/trogonengine/playtest/example/lamps"
)

const (
	scenePath = "../../testdata/scene.json"
	dir       = "../../testdata/scenarios"
)

func cli(t *testing.T, ctx context.Context, args ...string) ([]playtest.Case, error) {
	t.Helper()
	var out, diag bytes.Buffer
	err := run(ctx, append([]string{"-scene", scenePath, "-dir", dir}, args...), &out, &diag)
	var cases []playtest.Case
	sc := bufio.NewScanner(&out)
	for sc.Scan() {
		var c playtest.Case
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		cases = append(cases, c)
	}
	return cases, err
}

func openScene(t *testing.T) *lamps.Scene {
	t.Helper()
	data, err := os.ReadFile(scenePath)
	if err != nil {
		t.Fatal(err)
	}
	s, err := lamps.DecodeScene(data)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TestCLIAndEditorAgree runs the same portable scenarios through the
// command line and through the editor-facing Lab on the open scene. Both
// must report the same first failed action, seed, tick and hash.
func TestCLIAndEditorAgree(t *testing.T) {
	cases, err := cli(t, t.Context())
	if err == nil || err.Error() != "failed scenarios: 1 of 3" {
		t.Fatal(err)
	}
	if len(cases) != 3 {
		t.Fatal(cases)
	}
	lab := lamps.Lab{Project: lamps.Default(), Scene: openScene(t)}
	for _, want := range cases {
		data, err := os.ReadFile(filepath.Join(dir, want.Name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := lab.Run(t.Context(), want.Name, data)
		if err != nil || got != want {
			t.Fatalf("%s: editor %+v %v, CLI %+v", want.Name, got, err, want)
		}
		if want.Hash == "" || want.ScenarioHash == "" {
			t.Fatalf("%s: missing hash %+v", want.Name, want)
		}
	}
	storm := cases[2]
	if storm.Name != "storm" || storm.Failure != "expected lit cellar" || storm.Step != 5 || storm.Action != "wait" ||
		storm.Predicate != "lit" || storm.Seed != 1 || storm.Tick != 45 || storm.Previous != "toggle,wait,toggle,flicker" {
		t.Fatalf("first failure %+v", storm)
	}
	// The same steps under another seed flicker a different lamp and pass.
	if evening := cases[0]; evening.Name != "evening" || evening.Failure != "" || evening.Seed != 7 || evening.Tick != 46 {
		t.Fatalf("evening %+v", evening)
	}
	// A repeated run reproduces the hash.
	again, _ := cli(t, t.Context(), "-scenario", "storm")
	if len(again) != 1 || again[0] != storm {
		t.Fatal(again, storm)
	}
}

// TestEditorRunsUnsavedScene shows the Lab reads the open document, not
// the saved file: lighting the cellar in the editor makes storm pass.
func TestEditorRunsUnsavedScene(t *testing.T) {
	scene := openScene(t)
	scene.Lamps["cellar"] = true
	scene.Lamps["hall"] = true
	data, err := os.ReadFile(filepath.Join(dir, "storm.json"))
	if err != nil {
		t.Fatal(err)
	}
	// With hall already lit, the first toggle turns it off and fails.
	c, err := lamps.Lab{Project: lamps.Default(), Scene: scene}.Run(t.Context(), "storm", data)
	if err != nil || c.Step != 1 || c.Action != "toggle" || c.Tick != 1 || c.Failure == "" {
		t.Fatal(c, err)
	}
}

func TestCLICancelled(t *testing.T) {
	before, err := os.ReadFile(scenePath)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cases, err := cli(t, ctx)
	if !errors.Is(err, context.Canceled) || len(cases) != 0 {
		t.Fatal(cases, err)
	}
	after, err := os.ReadFile(scenePath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("scene file changed", err)
	}
}

func TestCLIRequests(t *testing.T) {
	ctx := t.Context()
	var out bytes.Buffer
	for _, args := range [][]string{
		{"extra"},
		{"-scene", "missing.json"},
		{"-scene", "../../testdata/scenarios/storm.json", "-dir", dir},
		{"-scene", scenePath, "-dir", "missing"},
		{"-scene", scenePath, "-dir", dir, "-scenario", "../x"},
		{"-bogus"},
	} {
		if err := run(ctx, args, &out, &out); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
	cases, err := cli(t, ctx, "-scenario", "porch")
	if err != nil || len(cases) != 1 || cases[0].Failure != "" {
		t.Fatal(cases, err)
	}
}
