# Trogon Playtest

Replay scenarios against your game and learn the first step, tick and state hash where one fails. It needs no window, renderer or engine.

[Documentation](https://trogonengine.github.io/docs/playtest/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/playtest@latest
```

Needs Go 1.27 or later.

## Run a scenario

Give a `Suite` a parser and a simulator. Your game supplies both.

```go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/trogonengine/playtest"
)

type route struct{ Steps, Goal int }

func main() {
	suite := playtest.Suite[route]{
		Parse: func(r io.Reader) (s route, err error) {
			err = json.NewDecoder(r).Decode(&s)
			return s, err
		},
		Simulate: func(_ context.Context, s route, c *playtest.Case) error {
			for x := range s.Steps { // run your game here
				c.Step, c.Tick, c.Action = x+1, uint64(x+1), "walk"
			}
			if s.Steps < s.Goal {
				return errors.New("the goal was not reached")
			}
			return nil
		},
	}
	result, _, err := suite.RunData(context.Background(), "corridor", []byte(`{"Steps": 3, "Goal": 4}`))
	if err != nil {
		log.Print(err)
	}
	fmt.Println(result.Evidence())
}
```

The printed record names the scenario, step, tick and failure, so another machine can look for the same one.

## Packages and examples

| Where | What |
| --- | --- |
| [`playtest`](suite.go) | Scenario suites, injected faults and reports |
| [`experiment`](experiment) | Compares how play changes when a parameter does |
| [`example/lamps`](example/lamps) | A small second project with its own scenarios |
| [Waterworks adapter](https://github.com/TrogonEngine/waterworks/tree/main/cmd/internal/playtest) | The same suite on a full game |

## Share a failure

[`Export`](regression.go) writes a failed case as a regression bundle: the scenario, its inputs, the first mismatch and the build. Paths are relative, and credentials, home paths, prompts and model replies are left out. [`Replay`](regression.go) runs the bundle in another checkout and reports whether the same mismatch appears.

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

No license has been chosen for this module yet.
