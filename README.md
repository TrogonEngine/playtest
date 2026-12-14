# Trogon Playtest

Give [Suite](suite.go) a parser and simulator to replay scenarios, compare hashes and test injected faults. See [parameter sweeps](experiment), a [minimal second project](example/lamps) and the [Waterworks adapter](https://github.com/TrogonEngine/waterworks/tree/main/cmd/internal/playtest).

[Export](regression.go) writes a failed case as a portable regression bundle: scenario, inputs, first mismatch (action, tick, hash) and build, with relative paths and without credentials, home paths, prompts or model replies. [Replay](regression.go) runs it in another checkout and reports whether the same mismatch reproduces.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
