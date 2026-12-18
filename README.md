# Trogon Playtest

Replay game scenarios without a window and pinpoint the first failing step, tick and game state.

Try the Lamps example from this checkout with Go 1.27 or later.

```sh
(cd example/lamps/testdata && go run ../cmd/lamps-playtest -scenario porch)
```

The porch light switches off at step 2, tick 6. Remove `-scenario porch` to run all three cases, including the deliberate failure in `storm`.

[Write a scenario](GUIDE.md#run-a-scenario) · [Lamps example](https://trogonengine.github.io/docs/playtest/example/lamps/) · [Replay a Waterworks failure](https://trogonengine.github.io/docs/tutorials/replay/)
