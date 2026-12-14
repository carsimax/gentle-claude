// Package cli implements the inventory command line.
package cli

import (
	"fmt"
	"io"
	"strconv"

	"example.com/inventory/internal/domain"
	"example.com/inventory/internal/export"
	"example.com/inventory/internal/pricing"
	"example.com/inventory/internal/report"
	"example.com/inventory/internal/store"
	"example.com/inventory/internal/tax"
)

const usage = `usage: inventory <command> [args]

commands:
  products                              list the catalog
  stock [SKU]                           stock levels (all, or one product)
  move SKU WAREHOUSE KIND QTY           record a receipt, issue or adjust
  movements [WAREHOUSE]                 list the movement log
  report low|value|turnover             reports
  export products|movements|valuation   CSV exports on stdout
  quote SKU QTY REGION                  price a line with tax
`

// Run executes args against s and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer, s *store.Memory) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "products":
		err = cmdProducts(stdout, s)
	case "stock":
		err = cmdStock(stdout, s, args[1:])
	case "move":
		err = cmdMove(stdout, s, args[1:])
	case "movements":
		err = cmdMovements(stdout, s, args[1:])
	case "report":
		err = cmdReport(stdout, s, args[1:])
	case "export":
		err = cmdExport(stdout, s, args[1:])
	case "quote":
		err = cmdQuote(stdout, s, args[1:])
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	return 0
}

func cmdProducts(w io.Writer, s *store.Memory) error {
	for _, p := range s.Products() {
		fmt.Fprintf(w, "%s  %-24s %9s\n", p.SKU, p.Name, p.Unit)
	}
	return nil
}

func cmdStock(w io.Writer, s *store.Memory, args []string) error {
	if len(args) == 1 {
		sku, err := domain.ParseSKU(args[0])
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s %d\n", sku, s.TotalStock(sku))
		return nil
	}
	for _, l := range s.Levels() {
		fmt.Fprintf(w, "%s %s %d\n", l.SKU, l.Warehouse, l.Qty)
	}
	return nil
}

func cmdMove(w io.Writer, s *store.Memory, args []string) error {
	if len(args) != 4 {
		return fmt.Errorf("move needs SKU WAREHOUSE KIND QTY")
	}
	sku, err := domain.ParseSKU(args[0])
	if err != nil {
		return err
	}
	qty, err := strconv.Atoi(args[3])
	if err != nil {
		return fmt.Errorf("%w: %q", domain.ErrInvalidQty, args[3])
	}
	mv, err := s.RecordMovement(domain.Movement{SKU: sku, Warehouse: args[1], Kind: domain.MovementKind(args[2]), Qty: qty})
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "recorded %s\n", mv.ID)
	return nil
}

func cmdMovements(w io.Writer, s *store.Memory, args []string) error {
	f := store.Filter{}
	if len(args) > 0 {
		f.Warehouse = args[0]
	}
	for _, m := range s.QueryMovements(f) {
		fmt.Fprintf(w, "%s %s %s %-7s %d\n", m.ID, m.Warehouse, m.SKU, m.Kind, m.Qty)
	}
	return nil
}

func cmdReport(w io.Writer, s *store.Memory, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("report needs low, value or turnover")
	}
	switch args[0] {
	case "low":
		return report.WriteLowStock(w, report.LowStock(s.Products(), s.Levels()))
	case "value":
		return report.WriteValuation(w, report.Valuation(s.Products(), s.Levels()))
	case "turnover":
		for _, r := range report.Turnover(s.Movements()) {
			fmt.Fprintf(w, "%s %d\n", r.SKU, r.Issued)
		}
		return nil
	}
	return fmt.Errorf("unknown report %q", args[0])
}

func cmdExport(w io.Writer, s *store.Memory, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("export needs products, movements or valuation")
	}
	switch args[0] {
	case "products":
		return export.Products(w, s.Products())
	case "movements":
		return export.Movements(w, s.Movements())
	case "valuation":
		return export.Valuation(w, report.Valuation(s.Products(), s.Levels()))
	}
	return fmt.Errorf("unknown export %q", args[0])
}

func cmdQuote(w io.Writer, s *store.Memory, args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("quote needs SKU QTY REGION")
	}
	sku, err := domain.ParseSKU(args[0])
	if err != nil {
		return err
	}
	qty, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("%w: %q", domain.ErrInvalidQty, args[1])
	}
	p, ok := s.Product(sku)
	if !ok {
		return fmt.Errorf("%w: %s", domain.ErrUnknownProduct, sku)
	}
	q, err := pricing.Price(p, qty, pricing.Options{})
	if err != nil {
		return err
	}
	t, err := tax.Compute(q.Net, p.TaxClass, args[2])
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "list %s discount %s net %s tax %s total %s\n", q.List, q.Discount, q.Net, t, q.Net+t)
	return nil
}
