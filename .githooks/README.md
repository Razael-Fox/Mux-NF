# Git hooks

Enable the shared hooks once per clone:

```sh
git config core.hooksPath .githooks
```

The pre-commit hook runs, for staged Go files: `gofmt -l`, then `go vet ./...` and `go test ./...`.
