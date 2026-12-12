# Trogon Playtest

Deterministic scenario reports, fault checks and parameter sweeps.

Supply a parser and a simulator to [Suite](suite.go). The runner records deterministic file hashes and case evidence. A fault hook can test whether a deliberate gameplay regression is detected. For repeated parameter comparisons, see [experiment](experiment). [Waterworks](https://github.com/TrogonEngine/waterworks/tree/main/cmd/internal/playtest) provides a complete game adapter.

## Development

Use Go 1.27.1. To test the pinned dependencies in a standalone checkout, run

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

Extracted from [Trogon](https://github.com/TrogonEngine/trogon/commit/397f5c803608bfee4ca7b4846186c48aba93b707). See the [SDK](https://github.com/TrogonEngine/trogon) for the module map and integration checks. No project-wide licence has been selected.
