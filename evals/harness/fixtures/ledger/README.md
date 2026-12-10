# ledger

A tiny ledger library and CLI.

## CLI

```
go run ./cmd/ledger list [--file entries.json]
```

`list` prints one line per entry: kind, description and amount in cents.
`--file` selects the JSON file (default `entries.json`).
