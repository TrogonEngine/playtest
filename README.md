# Trogon Playtest

Replay JSON scenarios against a game and record the step, tick and state where each run ended. The game supplies the parser and simulator. The runner needs Go 1.27 and works without a window or renderer.

## Run a scenario

From the repository root, run the [Lamps example](example/lamps) against its saved scene.

```sh
GOWORK=off go run ./example/lamps/cmd/lamps-playtest \
  -scene example/lamps/testdata/scene.json \
  -dir example/lamps/testdata/scenarios -scenario porch
```

The command prints one JSON record. [`porch`](example/lamps/testdata/scenarios/porch.json) waits five ticks and toggles the porch light, ending at step 2, tick 6. Omit `-scenario porch` to run all three cases. One fails on purpose. [`storm`](example/lamps/testdata/scenarios/storm.json) reports `expected lit cellar` at step 5, tick 45, and the command exits with status 1.

## Connect a game

Build a [`Suite[S]`](suite.go) for your scenario type `S`. See the [Lamps implementation](example/lamps/lamps.go) and the [Waterworks adapter](https://github.com/TrogonEngine/waterworks/tree/main/cmd/internal/playtest).

1. `Parse` validates the entire input, including game-specific limits. The runner caps each input at 1 MiB and stores the SHA-256 of the validated bytes in `Case.ScenarioHash`.
2. `Simulate` starts a fresh session. Set `Case.Step` to the one-based step being attempted and record the action, tick and game state hash in [`Case`](evidence.go). Return an error at the first failure. Its message goes into the report, so leave private data out.
3. An optional `CheckFault` runs after a successful baseline. Apply the fault to a disposable copy because both callbacks receive the same parsed scenario. Check `Fault.Status` separately from `Case.Failure`.

`Files(dir)` lists scenario names without the `.json` suffix, sorted by name. `Suite.Run` reports cases in the order requested, including duplicates. `Suite.RunData` takes a name and bytes for a single case, useful for an unsaved editor document.

Check both the returned error and each result. Invalid requests and cancellation stop a run. A malformed scenario or a failed simulation sets `Case.Failure` and lets the suite continue. `Case.Evidence()` encodes one case as JSON.

For [parameter sweeps](experiment), implement a checkpointed probe. The runner repeats the range in reverse, compares each step's state hash and checks the terminal observation before returning samples.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
