# inventory

A small stock and pricing service for a few warehouses. Standard library only.

    internal/domain   money, SKUs, products, warehouses, movements
    internal/store    in-memory store with stock levels and a movement log (JSON snapshots)
    internal/pricing  volume tiers, promo codes, quotes
    internal/tax      regional tax rates and exemptions
    internal/report   valuation, low stock, turnover, ABC classes
    internal/export   CSV and JSON-lines exports
    internal/api      HTTP handlers
    internal/cli      command-line commands
    internal/seed     the demo catalog
    internal/audit    append-only audit log
    internal/cache    small LRU cache
    internal/config   configuration from the environment

Run the tests with `go test ./...`. Try `go run ./cmd/inventory products`.
