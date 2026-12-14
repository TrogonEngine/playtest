# Lamps: a second project

A minimal scene of lamps that runs portable scenarios through the same [Suite](../../suite.go) as Waterworks, without importing it. The project registers named actions (`toggle`, `wait`, `flicker`) and predicates (`lit`, `dark`). A scenario refers only to those names, a seed and bounded ticks.

```sh
cd testdata && GOWORK=off go run ../cmd/lamps-playtest
```

The command runs the saved scene. `Lab` runs the open, possibly unsaved scene for an editor. Both report the same first failed action, seed, tick and hash. Each run simulates a decoded copy, so a cancelled run returns no result and leaves the scene unchanged.
