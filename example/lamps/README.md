# Lamps: a second project

A minimal scene of lamps that runs portable scenarios through the same [Suite](../../suite.go) as Waterworks, without importing it. The project registers named actions (`toggle`, `wait`, `flicker`) and predicates (`lit`, `dark`). A scenario refers only to those names, a seed and bounded ticks.

From this directory, run one passing case, then replay the full set.

```sh
cd testdata
GOWORK=off go run ../cmd/lamps-playtest -scenario porch
GOWORK=off go run ../cmd/lamps-playtest
```

The full set intentionally exits with status 1. Compare [evening](testdata/scenarios/evening.json) and [storm](testdata/scenarios/storm.json). The seed changes which lamp flickers. With seed 1, `storm` fails at step 5, tick 45, because the cellar is dark.

The command runs the saved scene. `Lab` runs the open, possibly unsaved scene for an editor. Both report the same first failed action, seed, tick and hash. Each run simulates a decoded copy, so a cancelled run returns no result and leaves the scene unchanged.
