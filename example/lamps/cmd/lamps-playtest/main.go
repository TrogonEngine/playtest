// Command lamps-playtest runs the lamps example's scenarios against a saved
// scene and prints one JSON record per scenario.
//
//	lamps-playtest -scene scene.json -dir scenarios [-scenario name]
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/trogonengine/playtest"
	"github.com/trogonengine/playtest/example/lamps"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("lamps-playtest", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	scene := flags.String("scene", "scene.json", "saved scene")
	dir := flags.String("dir", "scenarios", "scenario directory")
	name := flags.String("scenario", "", "one scenario stem, or every scenario when omitted")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	data, err := os.ReadFile(*scene)
	if err != nil {
		return errors.New("cannot read scene")
	}
	doc, err := lamps.DecodeScene(data)
	if err != nil {
		return err
	}
	// Run on the canonical encoding, as the editor does.
	if data, err = doc.Encode(); err != nil {
		return err
	}
	names := []string{*name}
	if *name == "" {
		if names, err = playtest.Files(*dir); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	enc := json.NewEncoder(out)
	failed := 0
	var writeErr error
	err = lamps.Default().Suite(data).Run(ctx, *dir, names, func(c playtest.Case, _ *playtest.Fault) {
		if c.Failure != "" {
			failed++
		}
		if writeErr = enc.Encode(c); writeErr != nil {
			cancel()
		}
	})
	if writeErr != nil {
		return writeErr
	}
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("failed scenarios: %d of %d", failed, len(names))
	}
	return nil
}
