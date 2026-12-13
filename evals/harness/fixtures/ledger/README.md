# ledger

A tiny ledger library and CLI.

## CLI

```
go run ./cmd/ledger list [--file entries.json]
```

`list` prints one line per entry: kind, description and amount in cents.
`--file` selects the JSON file (default `entries.json`).

```
go run ./cmd/ledger summary [--file entries.json]
```

`summary` prints the total of the credits and of the debits, for example
`credits: 2525.00`.

```
go run ./cmd/ledger export [--file entries.json]
```

`export` prints the entries as CSV (`description,kind,amount`) for
spreadsheets and import scripts, with the amount as a plain decimal.
